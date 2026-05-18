package monitor

import (
	"context"
	"fmt"
	"time"

	"secure_module/database"
	"secure_module/wireguard"
)

// publicKey -> session_id в БД
var activeSessions = make(map[string]int)

func StartSessionMonitor(interval time.Duration) {
	go func() {
		for {
			checkSessions()
			time.Sleep(interval)
		}
	}()
}

func checkSessions() {
	stats, err := wireguard.GetPeersStats()
	if err != nil {
		fmt.Println("Monitor error:", err)
		return
	}

	// Собираем текущих онлайн-пиров
	onlineNow := make(map[string]bool)

	for _, s := range stats {
		if !s.IsOnline {
			continue
		}

		onlineNow[s.PublicKey] = true

		// Ищем peer_id по public_key
		var peerID int
		err := database.Conn.QueryRow(context.Background(),
			"SELECT id FROM peers WHERE public_key = $1", s.PublicKey).Scan(&peerID)
		if err != nil {
			continue
		}

		if sessionID, exists := activeSessions[s.PublicKey]; exists {
			// Обновляем байты
			_, err = database.Conn.Exec(context.Background(),
				"UPDATE vpn_sessions SET bytes_received = $1, bytes_sent = $2 WHERE id = $3",
				s.BytesReceived, s.BytesSent, sessionID)
			if err != nil {
				fmt.Println("Monitor update error:", err)
			}
		} else {
			// Новая сессия
			var sessionID int
			err = database.Conn.QueryRow(context.Background(),
				"INSERT INTO vpn_sessions (peer_id, endpoint_ip, connected_at, bytes_received, bytes_sent) VALUES ($1, $2, $3, $4, $5) RETURNING id",
				peerID, s.Endpoint, time.Now(), s.BytesReceived, s.BytesSent).Scan(&sessionID)
			if err != nil {
				fmt.Println("Monitor insert error:", err)
				continue
			}
			activeSessions[s.PublicKey] = sessionID
			fmt.Printf("Session started for peer %d\n", peerID)
		}
	}

	// Закрываем сессии отключившихся
	for pubKey, sessionID := range activeSessions {
		if !onlineNow[pubKey] {
			_, err := database.Conn.Exec(context.Background(),
				"UPDATE vpn_sessions SET disconnected_at = $1 WHERE id = $2",
				time.Now(), sessionID)
			if err != nil {
				fmt.Println("Monitor close error:", err)
			}
			delete(activeSessions, pubKey)
			fmt.Printf("Session closed: %d\n", sessionID)
		}
	}
}
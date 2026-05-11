package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"secure_module/database"
	"secure_module/models"
)

func GetSessionsHandler(w http.ResponseWriter, r *http.Request){
	sessions := []models.Vpn_session{}

	rows, err := database.Conn.Query(context.Background(), `select v.id, v.peer_id, p.name, v.endpoint_ip, v.connected_at, v.disconnected_at, v.bytes_received, v.bytes_sent
													FROM vpn_sessions v
													JOIN peers p ON v.peer_id = p.id`)
	
	if err != nil {
		fmt.Println("Error to get data from db:", err)
	}

	for rows.Next(){
		session := models.Vpn_session{}
		err := rows.Scan(&session.Id, &session.PeerId, &session.PeerName, &session.EndpointIp, &session.ConnectedAt, &session.DisconnectedAt, &session.BytesReceived, &session.BytesSent)
		if err != nil {
			fmt.Println("Error to scan data:", err)
			continue
		}
		sessions = append(sessions, session)
	}
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(sessions)
	if err != nil {
		fmt.Println("Error to encode sessions:", err)
		return
	}
	fmt.Println("Sessions was sent!")
}	
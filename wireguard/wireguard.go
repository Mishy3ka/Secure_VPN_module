package wireguard

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"secure_module/config"
	"secure_module/models"
	"strconv"
	"strings"
	"time"
)

func GeneratePairKey() (string, string, error) {
	cmd := exec.Command("wg", "genkey")
	privateKey, err := cmd.Output()

	if err != nil {
		fmt.Println("Error to generate private key for new peer")
		return "", "", err
	}

	cmd = exec.Command("wg", "pubkey")
	cmd.Stdin = bytes.NewReader(privateKey)
	publickKey, err := cmd.Output()
	if err != nil {
		fmt.Println("Error to generate publick key for new peer")
		return "", "", err
	}

	return strings.TrimSpace(string(privateKey)), strings.TrimSpace(string(publickKey)), err
}

func AddPeer(publicKey, allowedIp string) error {
	cmd := exec.Command("wg", "set", "wg0", "peer", publicKey, "allowed-ips", allowedIp)
	err := cmd.Run()
	if err != nil {
		return err
	}
	return nil
}

func RemovePeer(publicKey string) error {
	cmd := exec.Command("wg", "set", "wg0", "peer", publicKey, "remove")
	err := cmd.Run()
	if err != nil {
		return err
	}
	return nil
}

func SaveConfig() error {
	cmd := exec.Command("wg-quick", "save", "wg0")
	err := cmd.Run()
	if err != nil {
		return err
	}
	return nil
}

func GenerateClientConfig(peerID int, privateKey, allowedIp string) error {
	configFile := fmt.Sprintf(`[Interface]
PrivateKey = %s
Address = %s

[Peer]
PublicKey = %s
Endpoint = %s
AllowedIPs = 10.8.0.0/24
PersistentKeepalive = 25`, privateKey, allowedIp, config.ServerPublicKey, config.AddressServer)

	return os.WriteFile(fmt.Sprintf("/etc/wireguard/users/%d.conf", peerID), []byte(configFile), 0600)
}

func GetPeersStats() ([]models.PeerStats, error) {
	cmd := exec.Command("wg", "show", "wg0", "dump")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	var stats []models.PeerStats

	for i, line := range lines {
		if i == 0 {
			continue
		}

		fields := strings.Split(line, "\t")
		if len(fields) < 8 {
			continue
		}

		var bytesReceived, bytesSent int64
		bytesReceived, _ = strconv.ParseInt(fields[5], 10, 64)
		bytesSent, _ = strconv.ParseInt(fields[6], 10, 64)

		handshake, _ := strconv.ParseInt(fields[4], 10, 64)
		isOnline := handshake > 0 && time.Now().Unix()-handshake < 150

		stats = append(stats, models.PeerStats{
			PublicKey:     fields[0],
			Endpoint:      fields[2],
			AllowedIps:    fields[3],
			BytesReceived: bytesReceived,
			BytesSent:     bytesSent,
			IsOnline:      isOnline,
			LastHandshake: handshake,
		})
	}

	return stats, nil
}

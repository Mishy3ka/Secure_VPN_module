package handlers

import (
	"fmt"
	"net/http"
	"encoding/json"
	"context"
	"os"

	"secure_module/models"
	"secure_module/database"
	"secure_module/wireguard"
)

// Функция определяющая метод запроса
func NavigatePeersHandler(w http.ResponseWriter, r *http.Request){
	switch r.Method{
		case http.MethodGet:
			getPeersHandler(w, r)
		case http.MethodPost:
			AddPeerHandler(w, r)
		case http.MethodDelete:
			deletePeerHandler(w, r)
		case http.MethodPut:
			updatePeerhandler(w, r)
		default:
			http.Error(w, "Method is not allowed", http.StatusMethodNotAllowed)
	}
}
//функция добавления пира
func AddPeerHandler(w http.ResponseWriter, r *http.Request){
	p := models.Peer{}

	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		fmt.Println("Error to encode requests bodies:",err)
		fmt.Fprint(w, "Error on server side(")
		return
	}

	clientPrivateKey, clientPublickKey, err := wireguard.GeneratePairKey()
	if err != nil {
		http.Error(w, "Error to generate clients keys", http.StatusInternalServerError)
		return
	}

	err = wireguard.AddPeer(clientPublickKey, p.Allowed_ip)
	if err != nil {
		http.Error(w, "Error to add peer to wg0", http.StatusInternalServerError)
		return
	}

	var peerId int
	err = database.Conn.QueryRow(context.Background(), "INSERT INTO peers (name, public_key, allowed_ip, created_by) VALUES ($1, $2, $3, $4) RETURNING id",
											   p.Name, clientPublickKey, p.Allowed_ip, 1).Scan(&peerId)
	if err != nil {
		fmt.Println("Error to insert peer to db:", err)
		http.Error(w, "Error to insert peer to db", http.StatusInternalServerError)
		return
	}

	err = wireguard.GenerateClientConfig(peerId, clientPrivateKey, p.Allowed_ip)
	if err != nil {
		http.Error(w, "Error to generate client config file", http.StatusInternalServerError)
		return
	}

	err = wireguard.SaveConfig()
	if err != nil {
		http.Error(w, "Error to save new client config", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "Peer:\nname:%s\npublic_key:%s\nHas saved!", p.Name, p.Allowed_ip)
	fmt.Println("Peer has saved!")

	database.LogEvent(1, "add_peer", fmt.Sprintf("Added peer: %s", p.Name))
}
//функция отправки пиров
func getPeersHandler(w http.ResponseWriter, r *http.Request) {
	peers := []models.Peer{}
	rows, err := database.Conn.Query(context.Background(), `SELECT p.id, p.name,p.public_key, p.allowed_ip, p.is_active,p.created_at ,a.username 
													FROM peers p
													JOIN admins a ON a.id = p.created_by`)
	if err != nil {
		fmt.Println("Error to get data from db:", err)
		return
	}

	for rows.Next() {
		p := models.Peer{}
		err := rows.Scan(&p.Id, &p.Name, &p.Public_key, &p.Allowed_ip, &p.Is_active, &p.Created_at, &p.Created_by)
		if err != nil {
			fmt.Println("Error to scan values from db:", err)
			continue
		}
		peers = append(peers, p)
	}
	
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(peers)
	if err != nil {
		fmt.Println("Error to ecnode json file:", err)
		return
	}

	fmt.Println("Peers was sent!")
}


func deletePeerHandler(w http.ResponseWriter, r *http.Request){
	peer := models.Peer{}

	err := json.NewDecoder(r.Body).Decode(&peer)
	if err != nil {
		fmt.Println("Error to encode json file:", err)
		return
	}

	var peerPublicKey string

	err = database.Conn.QueryRow(context.Background(), "SELECT public_key FROM peers WHERE id = $1", peer.Id).Scan(&peerPublicKey)
	
	if err != nil {
		fmt.Println("Error to get data from db")
		http.Error(w, "Error to get data from db", http.StatusInternalServerError)
		return
	}

	err = wireguard.RemovePeer(peerPublicKey)
	if err != nil {
		fmt.Println("Error to delete peer from wg0")
		http.Error(w, "Error to delete peer from wg0", http.StatusInternalServerError)
		return
	}

	err = os.Remove(fmt.Sprintf("/etc/wireguard/users/%d.conf", peer.Id))
	if err != nil {
		fmt.Println("Error to delete client config file with id:", peer.Id, err)
		http.Error(w, "Error to delete clients config file", http.StatusInternalServerError)
		return
	}

	err = wireguard.SaveConfig()
	if err != nil {
		fmt.Println("Error to save server config:", err)
		http.Error(w, "Error to save server config", http.StatusInternalServerError)
		return
	}

	res, err := database.Conn.Exec(context.Background(), "DELETE FROM peers WHERE id = $1", peer.Id)
	if err != nil {
		fmt.Println("Error to delete peer with id:",peer.Id, err)
		fmt.Fprintf(w, "Error to delete peer with id:%d\n", peer.Id)
		return
	}
	if res.RowsAffected() == 0 {
		fmt.Println("Not found peer with id:", peer.Id)
		fmt.Fprintln(w, "Not found peer with id:", peer.Id)
		return
	}

	fmt.Println("Peer has deleted!")
	fmt.Fprint(w, "Peer has deleted!")

	database.LogEvent(1, "delete_peer", fmt.Sprintf("Deleted peer with id: %d", peer.Id))
}


func updatePeerhandler(w http.ResponseWriter, r *http.Request){
	peer := models.Peer{}

	err := json.NewDecoder(r.Body).Decode(&peer)
	if err != nil {
		fmt.Println("Error to encode json file:", err)
		http.Error(w, "Error to decode request", http.StatusBadRequest)
		return
	}

	var peerPublicKey string
	var peerAllowedIp string

	err = database.Conn.QueryRow(context.Background(), "SELECT public_key, allowed_ip FROM peers WHERE id = $1", peer.Id).Scan(&peerPublicKey, &peerAllowedIp)
	if err != nil {
		fmt.Println("Error to get peer data:", err)
		http.Error(w, "Error to get peer data from db", http.StatusInternalServerError)
		return
	}

	if peer.Is_active {
		err = wireguard.AddPeer(peerPublicKey, peerAllowedIp)
	} else {
		err = wireguard.RemovePeer(peerPublicKey)
	}
	if err != nil {
		fmt.Println("Error to update peer in wg0:", err)
		http.Error(w, "Error to update peer in wg0", http.StatusInternalServerError)
		return
	}

	err = wireguard.SaveConfig()
	if err != nil {
		fmt.Println("Error to save config:", err)
		http.Error(w, "Error to save server config", http.StatusInternalServerError)
		return
	}

	rows, err := database.Conn.Exec(context.Background(), "UPDATE peers SET is_active = $1 WHERE id = $2", peer.Is_active, peer.Id)
	if err != nil {
		fmt.Println("Error to update peer with id:", peer.Id)
		http.Error(w, "Error to update peer in db", http.StatusInternalServerError)
		return
	}

	if rows.RowsAffected() == 0 {
		fmt.Println("Not found peer with id:", peer.Id)
		http.Error(w, "Peer not found", http.StatusNotFound)
		return
	}

	fmt.Println("Peer was updated!")
	fmt.Fprintln(w, "Peer was updated!")

	database.LogEvent(1, "update_peer", fmt.Sprintf("Updated peer id: %d, is_active: %v", peer.Id, peer.Is_active))
}

func GetPeerConfigHandler(w http.ResponseWriter, r *http.Request) {
	peerId := r.URL.Query().Get("id")

	file, err := os.ReadFile(fmt.Sprintf("/etc/wireguard/users/%s.conf", peerId))
	if err != nil {
		fmt.Println("Error to read file with name:", peerId)
		http.Error(w, "Config file not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Disposition", "attachment; filename=peer.conf")
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(file)
}
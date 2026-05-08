package handlers

import (
	"fmt"
	"net/http"
	"encoding/json"
	"context"

	"secure_module/models"
	"secure_module/database"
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
	
	_, err = database.Conn.Exec(context.Background(), "INSERT INTO peers (name, public_key, allowed_ip, created_by) VALUES ($1, $2, $3, $4)",
											   p.Name, p.Public_key, p.Allowed_ip, 1)
	if err != nil {
		fmt.Println("Error to insert peer to db:", err)
		return
	}
	fmt.Fprintf(w, "Peer:\nname:%s\npublic_key:%s\nHas saved!", p.Name, p.Allowed_ip)
	fmt.Println("Peer has saved!")

	database.LogEvent(1, "Add peer", fmt.Sprintf("Added peer: %s", p.Name))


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

	database.LogEvent(1, "Delete_peer", fmt.Sprintf("Deleted peer with id: %d", peer.Id))
}

func updatePeerhandler(w http.ResponseWriter, r *http.Request){
	peer := models.Peer{}

	err := json.NewDecoder(r.Body).Decode(&peer)
	if err != nil {
		fmt.Println("Error to encode json file:", err)
		return
	}

	rows, err := database.Conn.Exec(context.Background(), "UPDATE peers SET is_active = $1 WHERE id = $2", peer.Is_active, peer.Id)
	if err != nil {
		fmt.Println("Error to update peer with id:", peer.Id)
		return
	}

	if rows.RowsAffected() == 0 {
		fmt.Println("Not found peer with id:", peer.Id)
		return
	}

	fmt.Println("Peer was updated!")
	fmt.Fprintln(w, "Peer was updated!")

	database.LogEvent(1, "update_peer", fmt.Sprintf("Updated peer id: %d, is_active: %v", peer.Id, peer.Is_active))

}
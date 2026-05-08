package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"secure_module/models"
	"secure_module/database"
)


func GetEventsHandler(w http.ResponseWriter, r *http.Request){
	events := []models.System_events{}
	rows, err := database.Conn.Query(context.Background(), `select s.id, s.admin_id, a.username, s.event_type, s.details, s.created_at from system_events s
													JOIN admins a ON s.admin_id = a.id
													order by s.created_at `)
	
	if err != nil {
		fmt.Println("Error to get system_svents from db:", err)
		return
	}

	for rows.Next() {
		event := models.System_events{}
		err := rows.Scan(&event.Id, &event.AdminId, &event.AdminName, &event.EventType, &event.Details, &event.CreatedAt)
		if err != nil {
			fmt.Println("Error to scan values from db:", err)
			continue
		}
		events = append(events, event)
	}
	w.Header().Set("Content-type", "application/json")
		err = json.NewEncoder(w).Encode(events)
		if err != nil {
			fmt.Println("Error to encode json file events:", err)
			return
		}

		fmt.Println("Events has sent!")
}
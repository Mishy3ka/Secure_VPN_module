package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"secure_module/wireguard"
)

func GetPeersStatsHandler(w http.ResponseWriter, r *http.Request) {
	stats, err := wireguard.GetPeersStats()
	if err != nil {
		fmt.Println("Error to get peers stats:", err)
		http.Error(w, "Error to get peers stats", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
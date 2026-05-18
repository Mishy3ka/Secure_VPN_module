package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"secure_module/database"
	"secure_module/handlers"
	"secure_module/middleware"
	"secure_module/monitor"
)

func main() {
	err := database.Connect()
	if err != nil {
		fmt.Println("Error to connect db:", err)
		os.Exit(1)
	}

	defer database.Conn.Close()
	fmt.Println("Connection to database success!")

	http.HandleFunc("/login", handlers.CheckLoginHandler)
	http.HandleFunc("/peers", middleware.MiddlewareCheckToken(handlers.NavigatePeersHandler))
	http.HandleFunc("/events", middleware.MiddlewareCheckToken(handlers.GetEventsHandler))
	http.HandleFunc("/sessions", middleware.MiddlewareCheckToken(handlers.GetSessionsHandler))
	http.HandleFunc("/system-status", middleware.MiddlewareCheckToken(handlers.GetSystemStatus))
	http.HandleFunc("/peers/config", middleware.MiddlewareCheckToken(handlers.GetPeerConfigHandler))
	http.HandleFunc("/peers/stats", middleware.MiddlewareCheckToken(handlers.GetPeersStatsHandler))
	monitor.StartSessionMonitor(10 * time.Second)

	fmt.Println("Server is listening...")
	http.ListenAndServe(":8080", nil)

}

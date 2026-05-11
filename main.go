package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"secure_module/database"
	"secure_module/handlers"
	"secure_module/middleware"
)

func main() {
	err := database.Connect()
	if err != nil {
		fmt.Println("Error to connect db:", err)
		os.Exit(1)
	}

	defer database.Conn.Close(context.Background())
	fmt.Println("Connection to database success!")

	http.HandleFunc("/login", handlers.CheckLoginHandler)
	http.HandleFunc("/peers", middleware.MiddlewareCheckToken(handlers.NavigatePeersHandler))
	http.HandleFunc("/events", middleware.MiddlewareCheckToken(handlers.GetEventsHandler))
	http.HandleFunc("/sessions", middleware.MiddlewareCheckToken(handlers.GetSessionsHandler))
	http.HandleFunc("/system-status", middleware.MiddlewareCheckToken(handlers.GetSystemStatus))

	fmt.Println("Server is listening...")
	http.ListenAndServe(":8080", nil)

}

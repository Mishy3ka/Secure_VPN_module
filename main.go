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

func main(){
	err := database.Connect()
	if err != nil {
		fmt.Println("Error to connect db:", err)
		os.Exit(1)
	}

	defer database.Conn.Close(context.Background())
	fmt.Println("Connection to database success!")

	http.HandleFunc("/peers", middleware.MiddlewareCheckToken(handlers.NavigatePeersHandler))
	http.HandleFunc("/events", middleware.MiddlewareCheckToken(handlers.GetEventsHandler))
	http.HandleFunc("/login", handlers.CheckLoginHandler)
	
	fmt.Println("Server is listening...")
	http.ListenAndServe(":8080", nil)

}
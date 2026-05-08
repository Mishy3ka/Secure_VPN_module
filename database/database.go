package database

import (
	"context"
	"fmt"
	"secure_module/config"

	"github.com/jackc/pgx/v5"
)

var Conn *pgx.Conn

func Connect() error {
	var err error
	Conn, err = pgx.Connect(context.Background(), config.DatabaseUrl)
	return err
}
func LogEvent(admin int, event_type string, details string) {
	_, err := Conn.Exec(context.Background(), "INSERT INTO system_events (admin_id, event_type, details, created_at) VALUES ($1, $2, $3, NOW())", admin, event_type, details)
	if err != nil {
		fmt.Println("Error loging event:", err)
		return
	}
}


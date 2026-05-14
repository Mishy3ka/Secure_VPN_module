package database

import (
	"context"
	"fmt"
	"secure_module/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Conn *pgxpool.Pool

func Connect() error {
    pool, err := pgxpool.New(context.Background(), config.DatabaseUrl)
    if err != nil {
        return err
    }
    Conn = pool
    return nil
}

func LogEvent(admin int, event_type string, details string) {
	_, err := Conn.Exec(context.Background(), "INSERT INTO system_events (admin_id, event_type, details, created_at) VALUES ($1, $2, $3, NOW())", admin, event_type, details)
	if err != nil {
		fmt.Println("Error loging event:", err)
		return
	}
}


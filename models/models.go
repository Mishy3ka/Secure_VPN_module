package models

import (
	"time"
)

type ResponseToken struct {
	Token string `json:"token"`
}

type Admin struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Peer struct {
	Id         int       `json:"id"`
	Name       string    `json:"name"`
	Public_key string    `json:"public_key"`
	Allowed_ip string    `json:"allowed_ip"`
	Is_active  bool      `json:"is_active"`
	Created_at time.Time `json:"created_at"`
	Created_by string    `json:"created_by"` //7
}

type System_events struct {
	Id        int       `json:"id"`
	AdminId   int       `json:"admin_id"`
	AdminName string    `json:"admin_name"`
	EventType string    `json:"event_type"`
	Details   string    `json:"details"`
	CreatedAt time.Time `json:"created_at"` //6
}
	
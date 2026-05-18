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

type Vpn_session struct {
	Id             int        `json:"id"`
	PeerId         int        `json:"peer_id"`
	PeerName       string     `json:"peer_name"`
	EndpointIp     string     `json:"endpoint_ip"`
	ConnectedAt    time.Time  `json:"connected_at"`
	DisconnectedAt *time.Time `json:"disconnected_at"`
	BytesReceived  int64      `json:"bytes_received"`
	BytesSent      int64      `json:"bytes_sent"`
}

type SystemStatus struct {
	CpuPercentUsage  float64 `json:"cpu_percent_usage"`  // Нагрузка на CPU
	RamTotalMemory   uint64  `json:"ram_total_memory"`   // Сколько всего памяти
	RamMemoryUsage   uint64  `json:"ram_memory_usage"`   //Сколько гигабайт занято
	RamPercentUsage float64 `json:"ram_percent_usage"`  // Какая нагрузка в процентах
	DiskTotalMemory  uint64  `json:"disk_total_memory"`  // Сколько всего памяти на диске
	DiskMemoryUsage  uint64  `json:"disk_memory_usage"`  // Сколько гигабайт занято
	DiskPercentUsage float64 `json:"disk_percent_usage"` // Сколько занято места на диске в процентах
	Uptime           uint64  `json:"uptime"`             // Время работы системы
} // 8


type PeerStats struct {
    PublicKey      string `json:"public_key"`
    Endpoint       string `json:"endpoint"`
    AllowedIps     string `json:"allowed_ips"`
    BytesReceived  int64  `json:"bytes_received"`
    BytesSent      int64  `json:"bytes_sent"`
    IsOnline       bool   `json:"is_online"`
	LastHandshake  int64  `json:"last_handshake"`
}

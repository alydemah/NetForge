package model

import (
	"time"

	"github.com/google/uuid"
)

type InterfaceMetrics struct {
	ID            int64     `json:"id" db:"id"`
	FirewallID    uuid.UUID `json:"firewall_id" db:"firewall_id"`
	InterfaceName string    `json:"interface_name" db:"interface_name"`
	BytesIn       int64     `json:"bytes_in" db:"bytes_in"`
	BytesOut      int64     `json:"bytes_out" db:"bytes_out"`
	PacketsIn     int64     `json:"packets_in" db:"packets_in"`
	PacketsOut    int64     `json:"packets_out" db:"packets_out"`
	ErrorsIn      int       `json:"errors_in" db:"errors_in"`
	ErrorsOut     int       `json:"errors_out" db:"errors_out"`
	RecordedAt    time.Time `json:"recorded_at" db:"recorded_at"`
}

type SystemMetrics struct {
	CPU        float64 `json:"cpu"`
	Memory     float64 `json:"memory"`
	Disk       float64 `json:"disk"`
	Uptime     int64   `json:"uptime"`
	Version    string  `json:"version"`
}

type GatewayMetrics struct {
	Name      string  `json:"name"`
	Address   string  `json:"address"`
	LatencyMs float64 `json:"latency_ms"`
	LossPct   float64 `json:"loss_pct"`
	Status    string  `json:"status"`
}

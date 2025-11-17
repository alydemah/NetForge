package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type FirewallStatus string

const (
	StatusOnline  FirewallStatus = "online"
	StatusOffline FirewallStatus = "offline"
	StatusError   FirewallStatus = "error"
	StatusUnknown FirewallStatus = "unknown"
)

type Firewall struct {
	ID           uuid.UUID      `json:"id" db:"id"`
	Name         string         `json:"name" db:"name"`
	Hostname     string         `json:"hostname" db:"hostname"`
	APIURL       string         `json:"api_url" db:"api_url"`
	APIKey       string         `json:"-" db:"api_key"`
	APISecret    string         `json:"-" db:"api_secret"`
	FirewallType string         `json:"firewall_type" db:"firewall_type"`
	VerifyTLS    bool           `json:"verify_tls" db:"verify_tls"`
	PollInterval int            `json:"poll_interval" db:"poll_interval"`
	Status       FirewallStatus `json:"status" db:"status"`
	LastSyncAt   *time.Time     `json:"last_sync_at" db:"last_sync_at"`
	LastError    *string            `json:"last_error" db:"last_error"`
	Metadata     json.RawMessage   `json:"metadata,omitempty" db:"metadata"`
	CreatedAt    time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at" db:"updated_at"`
}

type CreateFirewallInput struct {
	Name         string `json:"name" binding:"required"`
	Hostname     string `json:"hostname"`
	APIURL       string `json:"api_url" binding:"required"`
	APIKey       string `json:"api_key" binding:"required"`
	APISecret    string `json:"api_secret" binding:"required"`
	FirewallType string `json:"firewall_type"`
	VerifyTLS    *bool  `json:"verify_tls"`
	PollInterval *int   `json:"poll_interval"`
}

type UpdateFirewallInput struct {
	Name         *string `json:"name"`
	Hostname     *string `json:"hostname"`
	APIURL       *string `json:"api_url"`
	APIKey       *string `json:"api_key"`
	APISecret    *string `json:"api_secret"`
	VerifyTLS    *bool   `json:"verify_tls"`
	PollInterval *int    `json:"poll_interval"`
}

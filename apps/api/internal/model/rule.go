package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type RuleAction string

const (
	RulePass  RuleAction = "pass"
	RuleBlock RuleAction = "block"
	RuleReject RuleAction = "reject"
)

type FirewallRule struct {
	UUID        string     `json:"uuid"`
	Interface   string     `json:"interface"`
	Action      RuleAction `json:"action"`
	Direction   string     `json:"direction"`
	Protocol    string     `json:"protocol"`
	Source      string     `json:"source"`
	Destination string     `json:"destination"`
	DstPort     string     `json:"dst_port,omitempty"`
	Description string     `json:"description"`
	Enabled     bool       `json:"enabled"`
	Log         bool       `json:"log"`
	Sequence    int        `json:"sequence"`
	IPProtocol  string     `json:"ip_protocol,omitempty"`
}

type RuleChange struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	FirewallID   uuid.UUID       `json:"firewall_id" db:"firewall_id"`
	Action       string          `json:"action" db:"action"`
	RuleData     json.RawMessage `json:"rule_data" db:"rule_data"`
	PreviousData json.RawMessage `json:"previous_data,omitempty" db:"previous_data"`
	SimulationID *string         `json:"simulation_id,omitempty" db:"simulation_id"`
	Applied      bool            `json:"applied" db:"applied"`
	AppliedAt    *time.Time      `json:"applied_at,omitempty" db:"applied_at"`
	AppliedBy    *string         `json:"applied_by,omitempty" db:"applied_by"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
}

type SimulateRuleInput struct {
	Action string       `json:"action" binding:"required"`
	Rule   FirewallRule `json:"rule" binding:"required"`
}

type SimulationResult struct {
	SimulationID string           `json:"simulation_id"`
	Status       string           `json:"status"`
	Impact       SimulationImpact `json:"impact"`
}

type SimulationImpact struct {
	AffectedDevices int      `json:"affected_devices"`
	AffectedVLANs   []string `json:"affected_vlans"`
	Conflicts       []string `json:"conflicts"`
	Warnings        []string `json:"warnings"`
}

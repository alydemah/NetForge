package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type NodeType string

const (
	NodeFirewall  NodeType = "firewall"
	NodeInterface NodeType = "interface"
	NodeVLAN      NodeType = "vlan"
	NodeDevice    NodeType = "device"
	NodeGateway   NodeType = "gateway"
	NodeVPN       NodeType = "vpn"
)

type EdgeType string

const (
	EdgeUpstream  EdgeType = "upstream"
	EdgeVLANTrunk EdgeType = "vlan_trunk"
	EdgeConnected EdgeType = "connected"
	EdgeTunnel    EdgeType = "tunnel"
)

type TopologyNode struct {
	ID       string          `json:"id"`
	Type     NodeType        `json:"type"`
	Label    string          `json:"label"`
	Data     json.RawMessage `json:"data"`
	Position *Position       `json:"position,omitempty"`
}

type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type TopologyEdge struct {
	Source string   `json:"source"`
	Target string   `json:"target"`
	Type   EdgeType `json:"type"`
}

type TopologyGraph struct {
	Nodes []TopologyNode `json:"nodes"`
	Edges []TopologyEdge `json:"edges"`
}

type TopologySummary struct {
	Interfaces    int `json:"interfaces"`
	VLANs         int `json:"vlans"`
	Devices       int `json:"devices"`
	FirewallRules int `json:"firewall_rules"`
	Gateways      int `json:"gateways"`
	VPNTunnels    int `json:"vpn_tunnels"`
}

type TopologySnapshot struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	FirewallID    uuid.UUID       `json:"firewall_id" db:"firewall_id"`
	Graph         json.RawMessage `json:"graph" db:"graph"`
	Summary       json.RawMessage `json:"summary" db:"summary"`
	NodePositions json.RawMessage `json:"node_positions" db:"node_positions"`
	Label         *string         `json:"label" db:"label"`
	AutoSaved     bool            `json:"auto_saved" db:"auto_saved"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
}

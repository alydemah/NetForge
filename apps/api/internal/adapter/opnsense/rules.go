package opnsense

import (
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/alydemah/netforge/apps/api/internal/model"
)

// xmlConfig represents the top-level OPNsense config.xml structure
type xmlConfig struct {
	Filter xmlFilter `xml:"filter"`
}

type xmlFilter struct {
	Rules []xmlRule `xml:"rule"`
}

type xmlRule struct {
	Type        string    `xml:"type"`
	Interface   string    `xml:"interface"`
	IPProtocol  string    `xml:"ipprotocol"`
	StateType   string    `xml:"statetype"`
	Description string    `xml:"descr"`
	Direction   string    `xml:"direction"`
	Floating    string    `xml:"floating"`
	Log         string    `xml:"log"`
	Quick       string    `xml:"quick"`
	Protocol    string    `xml:"protocol"`
	Source      xmlTarget `xml:"source"`
	Destination xmlTarget `xml:"destination"`
	Disabled    string    `xml:"disabled"`
	Updated     xmlMeta   `xml:"updated"`
	Created     xmlMeta   `xml:"created"`
}

type xmlTarget struct {
	Any     string `xml:"any"`
	Address string `xml:"address"`
	Network string `xml:"network"`
	Port    string `xml:"port"`
	Not     string `xml:"not"`
}

type xmlMeta struct {
	Username    string `xml:"username"`
	Time        string `xml:"time"`
	Description string `xml:"description"`
}

func (t xmlTarget) String() string {
	if t.Any != "" {
		return "any"
	}
	if t.Network != "" {
		return t.Network
	}
	if t.Address != "" {
		return t.Address
	}
	return "any"
}

func (c *Client) GetFirewallRules() ([]model.FirewallRule, error) {
	// Download the full config XML via the backup API
	data, err := c.getRaw("/api/core/backup/download/this")
	if err != nil {
		return nil, fmt.Errorf("downloading config for rules: %w", err)
	}

	var cfg xmlConfig
	if err := xml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config XML: %w", err)
	}

	var rules []model.FirewallRule
	for i, xr := range cfg.Filter.Rules {
		action := model.RuleAction(xr.Type)
		if action != model.RulePass && action != model.RuleBlock && action != model.RuleReject {
			action = model.RulePass
		}

		iface := xr.Interface
		if iface == "" && xr.Floating == "yes" {
			iface = "floating"
		}
		// Normalize multi-interface to readable form
		if strings.Contains(iface, ",") {
			iface = "multi (" + iface + ")"
		}

		src := xr.Source.String()
		if xr.Source.Not != "" {
			src = "!" + src
		}

		dst := xr.Destination.String()
		if xr.Destination.Not != "" {
			dst = "!" + dst
		}

		proto := xr.Protocol
		if proto == "" {
			proto = "any"
		}

		direction := xr.Direction
		if direction == "" {
			direction = "in"
		}

		rule := model.FirewallRule{
			UUID:        fmt.Sprintf("rule-%d", i),
			Interface:   iface,
			Action:      action,
			Direction:   direction,
			Protocol:    proto,
			Source:      src,
			Destination: dst,
			DstPort:     xr.Destination.Port,
			Description: xr.Description,
			Enabled:     xr.Disabled == "",
			Log:         xr.Log != "",
			Sequence:    i + 1,
			IPProtocol:  xr.IPProtocol,
		}

		rules = append(rules, rule)
	}

	return rules, nil
}

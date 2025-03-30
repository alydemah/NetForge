package opnsense

import (
	"fmt"
	"strconv"

	"github.com/alydemah/netforge/apps/api/internal/model"
)

func (c *Client) GetFirewallRules() ([]model.FirewallRule, error) {
	data, err := c.post("/api/firewall/filter/searchRule", nil)
	if err != nil {
		return nil, fmt.Errorf("fetching firewall rules: %w", err)
	}

	var resp RuleSearchResponse
	if err := decodeResponse(data, &resp); err != nil {
		return nil, err
	}

	var rules []model.FirewallRule
	for _, row := range resp.Rows {
		seq, _ := strconv.Atoi(row.Sequence)
		rule := model.FirewallRule{
			UUID:        row.UUID,
			Interface:   row.Interface,
			Action:      model.RuleAction(row.Action),
			Direction:   row.Direction,
			Protocol:    row.Protocol,
			Source:      row.Source,
			Destination: row.Destination,
			DstPort:     row.DstPort,
			Description: row.Description,
			Enabled:     row.Enabled == "1",
			Log:         row.Log == "1",
			Sequence:    seq,
		}
		rules = append(rules, rule)
	}

	return rules, nil
}

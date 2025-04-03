package service

import (
	"fmt"
	"net"
	"strings"

	"github.com/google/uuid"

	"github.com/alydemah/netforge/apps/api/internal/adapter/opnsense"
	"github.com/alydemah/netforge/apps/api/internal/model"
	"github.com/alydemah/netforge/apps/api/internal/repository"
)

type RuleService struct {
	fwRepo   *repository.FirewallRepository
	ruleRepo *repository.RuleChangeRepository
}

func NewRuleService(fwRepo *repository.FirewallRepository, ruleRepo *repository.RuleChangeRepository) *RuleService {
	return &RuleService{
		fwRepo:   fwRepo,
		ruleRepo: ruleRepo,
	}
}

func (s *RuleService) GetRules(firewallID uuid.UUID) ([]model.FirewallRule, error) {
	fw, err := s.fwRepo.GetByID(firewallID)
	if err != nil {
		return nil, err
	}

	client := opnsense.NewClient(fw.APIURL, fw.APIKey, fw.APISecret, fw.VerifyTLS)
	return client.GetFirewallRules()
}

func (s *RuleService) SimulateRule(firewallID uuid.UUID, input model.SimulateRuleInput) (*model.SimulationResult, error) {
	// Get current rules to analyze conflicts
	rules, err := s.GetRules(firewallID)
	if err != nil {
		return nil, fmt.Errorf("fetching current rules: %w", err)
	}

	simID := fmt.Sprintf("sim-%s", uuid.New().String()[:8])

	result := &model.SimulationResult{
		SimulationID: simID,
		Status:       "analyzed",
		Impact: model.SimulationImpact{
			AffectedVLANs: []string{},
			Conflicts:     []string{},
			Warnings:      []string{},
		},
	}

	// Analyze impact
	newRule := input.Rule

	// Check for shadowed rules (rules that would override this one)
	for _, existing := range rules {
		if existing.Interface == newRule.Interface && existing.Direction == newRule.Direction {
			if isSubnet(newRule.Source, existing.Source) && isSubnet(newRule.Destination, existing.Destination) {
				if existing.Sequence < newRule.Sequence {
					result.Impact.Conflicts = append(result.Impact.Conflicts,
						fmt.Sprintf("Rule '%s' (seq %d) may shadow this rule", existing.Description, existing.Sequence))
				}
			}
		}
	}

	// Estimate affected devices based on source/destination subnets
	result.Impact.AffectedDevices = estimateAffectedDevices(newRule.Source, newRule.Destination)

	// Generate warnings
	if newRule.Action == model.RuleBlock && strings.Contains(newRule.Destination, ":53") {
		result.Impact.Warnings = append(result.Impact.Warnings,
			"This rule may block DNS traffic. Consider adding an explicit DNS allow rule.")
	}

	if newRule.Protocol == "any" && newRule.Action == model.RuleBlock {
		result.Impact.Warnings = append(result.Impact.Warnings,
			"Blocking all protocols may prevent essential services. Consider being more specific.")
	}

	return result, nil
}

type AuditResult struct {
	TotalRules    int            `json:"total_rules"`
	DisabledRules int            `json:"disabled_rules"`
	Conflicts     []AuditIssue   `json:"conflicts"`
	Shadows       []AuditIssue   `json:"shadows"`
	Warnings      []AuditIssue   `json:"warnings"`
}

type AuditIssue struct {
	Severity    string `json:"severity"` // critical, warning, info
	Message     string `json:"message"`
	RuleUUID    string `json:"rule_uuid,omitempty"`
	RelatedUUID string `json:"related_uuid,omitempty"`
}

func (s *RuleService) AuditRules(firewallID uuid.UUID) (*AuditResult, error) {
	rules, err := s.GetRules(firewallID)
	if err != nil {
		return nil, err
	}

	result := &AuditResult{
		TotalRules: len(rules),
		Conflicts:  []AuditIssue{},
		Shadows:    []AuditIssue{},
		Warnings:   []AuditIssue{},
	}

	for i, rule := range rules {
		if !rule.Enabled {
			result.DisabledRules++
		}

		// Check for overly broad rules
		if rule.Source == "any" && rule.Destination == "any" && rule.Protocol == "any" {
			result.Warnings = append(result.Warnings, AuditIssue{
				Severity: "warning",
				Message:  fmt.Sprintf("Rule '%s' matches all traffic — verify this is intentional", rule.Description),
				RuleUUID: rule.UUID,
			})
		}

		// Check for potential shadows
		for j := i + 1; j < len(rules); j++ {
			other := rules[j]
			if rule.Interface == other.Interface && rule.Direction == other.Direction {
				if rule.Source == other.Source && rule.Destination == other.Destination {
					result.Shadows = append(result.Shadows, AuditIssue{
						Severity:    "warning",
						Message:     fmt.Sprintf("Rule '%s' may shadow '%s' (same source/dest)", rule.Description, other.Description),
						RuleUUID:    other.UUID,
						RelatedUUID: rule.UUID,
					})
				}
			}
		}
	}

	return result, nil
}

func isSubnet(a, b string) bool {
	if a == "any" || b == "any" {
		return true
	}
	_, aNet, aErr := net.ParseCIDR(a)
	_, bNet, bErr := net.ParseCIDR(b)
	if aErr != nil || bErr != nil {
		return a == b
	}
	return bNet.Contains(aNet.IP) || aNet.Contains(bNet.IP)
}

func estimateAffectedDevices(source, dest string) int {
	// Rough estimation based on subnet size
	count := 0
	for _, cidr := range []string{source, dest} {
		if cidr == "any" {
			count += 254
			continue
		}
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		ones, bits := network.Mask.Size()
		hostBits := bits - ones
		if hostBits > 0 && hostBits <= 24 {
			count += (1 << hostBits) - 2
		}
	}
	return count
}

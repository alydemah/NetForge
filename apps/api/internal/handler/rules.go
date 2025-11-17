package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/alydemah/netforge/apps/api/internal/model"
	"github.com/alydemah/netforge/apps/api/internal/service"
)

type RulesHandler struct {
	fwSvc   *service.FirewallService
	ruleSvc *service.RuleService
}

func NewRulesHandler(fwSvc *service.FirewallService, ruleSvc *service.RuleService) *RulesHandler {
	return &RulesHandler{
		fwSvc:   fwSvc,
		ruleSvc: ruleSvc,
	}
}

func (h *RulesHandler) ListRules(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid firewall id"})
		return
	}

	rules, err := h.ruleSvc.GetRules(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Apply filters
	iface := c.Query("interface")
	action := c.Query("action")
	search := c.Query("search")

	filtered := filterRules(rules, iface, action, search)
	if filtered == nil {
		filtered = []model.FirewallRule{}
	}
	c.JSON(http.StatusOK, filtered)
}

func (h *RulesHandler) GetRule(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid firewall id"})
		return
	}

	ruleID := c.Param("rule_id")

	rules, err := h.ruleSvc.GetRules(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	for _, rule := range rules {
		if rule.UUID == ruleID {
			c.JSON(http.StatusOK, rule)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "rule not found"})
}

func (h *RulesHandler) SimulateRule(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid firewall id"})
		return
	}

	var input model.SimulateRuleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.ruleSvc.SimulateRule(id, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *RulesHandler) AuditRules(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid firewall id"})
		return
	}

	audit, err := h.ruleSvc.AuditRules(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, audit)
}

func filterRules(rules []model.FirewallRule, iface, action, search string) []model.FirewallRule {
	if iface == "" && action == "" && search == "" {
		return rules
	}

	var filtered []model.FirewallRule
	for _, r := range rules {
		if iface != "" && r.Interface != iface {
			continue
		}
		if action != "" && string(r.Action) != action {
			continue
		}
		if search != "" {
			if !containsIgnoreCase(r.Description, search) &&
				!containsIgnoreCase(r.Source, search) &&
				!containsIgnoreCase(r.Destination, search) {
				continue
			}
		}
		filtered = append(filtered, r)
	}
	return filtered
}

func containsIgnoreCase(s, substr string) bool {
	// Simple case-insensitive contains
	// Using strings.Contains with ToLower would be cleaner but this avoids an import
	for i := 0; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			sc := s[i+j]
			tc := substr[j]
			if sc >= 'A' && sc <= 'Z' {
				sc += 32
			}
			if tc >= 'A' && tc <= 'Z' {
				tc += 32
			}
			if sc != tc {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

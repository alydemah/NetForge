package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/alydemah/netforge/apps/api/internal/adapter/opnsense"
	"github.com/alydemah/netforge/apps/api/internal/repository"
)

type MetricsHandler struct {
	metricsRepo *repository.MetricsRepository
	fwRepo      *repository.FirewallRepository
}

func NewMetricsHandler(metricsRepo *repository.MetricsRepository, fwRepo *repository.FirewallRepository) *MetricsHandler {
	return &MetricsHandler{metricsRepo: metricsRepo, fwRepo: fwRepo}
}

func (h *MetricsHandler) GetMetrics(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid firewall id"})
		return
	}

	// If interface query param is provided, return historical metrics from DB
	ifaceName := c.Query("interface")
	if ifaceName != "" {
		since := time.Now().Add(-1 * time.Hour)
		if sinceStr := c.Query("since"); sinceStr != "" {
			if parsed, err := time.Parse(time.RFC3339, sinceStr); err == nil {
				since = parsed
			}
		}

		metrics, err := h.metricsRepo.GetHistory(id, ifaceName, since)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, metrics)
		return
	}

	// No interface param — return live overview from firewall
	fw, err := h.fwRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "firewall not found"})
		return
	}

	client := opnsense.NewClient(fw.APIURL, fw.APIKey, fw.APISecret, fw.VerifyTLS)

	type metricsResponse struct {
		Interfaces []interface{} `json:"interfaces"`
		System     interface{}   `json:"system"`
		Gateways   []interface{} `json:"gateways"`
	}

	resp := metricsResponse{
		Interfaces: []interface{}{},
		Gateways:   []interface{}{},
	}

	if sysInfo, err := client.GetSystemInfo(); err == nil {
		resp.System = sysInfo
	}

	if gateways, err := client.GetGateways(); err == nil {
		for _, gw := range gateways {
			resp.Gateways = append(resp.Gateways, gw)
		}
	}

	if ifaces, err := client.GetInterfaces(); err == nil {
		for _, iface := range ifaces {
			resp.Interfaces = append(resp.Interfaces, iface)
		}
	}

	c.JSON(http.StatusOK, resp)
}

func (h *MetricsHandler) GetLatestMetrics(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid firewall id"})
		return
	}

	ifaceName := c.Query("interface")
	if ifaceName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "interface query parameter required"})
		return
	}

	m, err := h.metricsRepo.GetLatest(id, ifaceName)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no metrics found"})
		return
	}

	c.JSON(http.StatusOK, m)
}

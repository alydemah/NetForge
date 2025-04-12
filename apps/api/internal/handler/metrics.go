package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/alydemah/netforge/apps/api/internal/repository"
)

type MetricsHandler struct {
	metricsRepo *repository.MetricsRepository
}

func NewMetricsHandler(metricsRepo *repository.MetricsRepository) *MetricsHandler {
	return &MetricsHandler{metricsRepo: metricsRepo}
}

func (h *MetricsHandler) GetMetrics(c *gin.Context) {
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

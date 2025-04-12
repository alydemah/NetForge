package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/alydemah/netforge/apps/api/internal/model"
	"github.com/alydemah/netforge/apps/api/internal/repository"
	"github.com/alydemah/netforge/apps/api/internal/service"
)

type TopologyHandler struct {
	fwSvc    *service.FirewallService
	snapRepo *repository.SnapshotRepository
}

func NewTopologyHandler(fwSvc *service.FirewallService, snapRepo *repository.SnapshotRepository) *TopologyHandler {
	return &TopologyHandler{
		fwSvc:    fwSvc,
		snapRepo: snapRepo,
	}
}

func (h *TopologyHandler) GetTopology(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid firewall id"})
		return
	}

	// Try to get latest snapshot first
	snap, err := h.snapRepo.GetLatest(id)
	if err != nil {
		// No snapshot exists, trigger a sync
		graph, summary, syncErr := h.fwSvc.SyncTopology(id)
		if syncErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": syncErr.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"firewall_id": id,
			"graph":       graph,
			"summary":     summary,
		})
		return
	}

	var graph model.TopologyGraph
	var summary model.TopologySummary
	_ = json.Unmarshal(snap.Graph, &graph)
	_ = json.Unmarshal(snap.Summary, &summary)

	c.JSON(http.StatusOK, gin.H{
		"firewall_id": id,
		"last_sync":   snap.CreatedAt,
		"graph":       graph,
		"summary":     summary,
	})
}

func (h *TopologyHandler) ListSnapshots(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid firewall id"})
		return
	}

	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	snapshots, err := h.snapRepo.ListByFirewall(id, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, snapshots)
}

func (h *TopologyHandler) GetSnapshot(c *gin.Context) {
	sid, err := uuid.Parse(c.Param("sid"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid snapshot id"})
		return
	}

	snap, err := h.snapRepo.GetByID(sid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "snapshot not found"})
		return
	}

	c.JSON(http.StatusOK, snap)
}

func (h *TopologyHandler) SaveSnapshot(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid firewall id"})
		return
	}

	var input struct {
		Label string `json:"label"`
	}
	_ = c.ShouldBindJSON(&input)

	// Get current topology
	graph, summary, syncErr := h.fwSvc.SyncTopology(id)
	if syncErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": syncErr.Error()})
		return
	}

	graphJSON, _ := json.Marshal(graph)
	summaryJSON, _ := json.Marshal(summary)

	snap := &model.TopologySnapshot{
		FirewallID: id,
		Graph:      graphJSON,
		Summary:    summaryJSON,
		AutoSaved:  false,
	}
	if input.Label != "" {
		snap.Label = &input.Label
	}

	if err := h.snapRepo.Create(snap); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, snap)
}

func (h *TopologyHandler) SaveLayout(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid firewall id"})
		return
	}

	var positions json.RawMessage
	if err := c.ShouldBindJSON(&positions); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Save to latest snapshot
	snap, err := h.snapRepo.GetLatest(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no topology snapshot found"})
		return
	}

	if err := h.snapRepo.SaveNodePositions(snap.ID, positions); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "saved"})
}

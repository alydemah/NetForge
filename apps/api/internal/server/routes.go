package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) setupRoutes() {
	s.router.Use(corsMiddleware(s.cfg.CORSOrigins))

	// Health check
	s.router.GET("/api/v1/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "netforge",
			"version": "0.1.0",
		})
	})

	v1 := s.router.Group("/api/v1")

	// Firewalls
	if s.firewallHandler != nil {
		fw := v1.Group("/firewalls")
		fw.GET("", s.firewallHandler.List)
		fw.POST("", s.firewallHandler.Create)
		fw.GET("/:id", s.firewallHandler.Get)
		fw.PUT("/:id", s.firewallHandler.Update)
		fw.DELETE("/:id", s.firewallHandler.Delete)
		fw.POST("/:id/test", s.firewallHandler.TestConnection)
		fw.POST("/:id/sync", s.firewallHandler.Sync)

		// Topology
		if s.topologyHandler != nil {
			fw.GET("/:id/topology", s.topologyHandler.GetTopology)
			fw.GET("/:id/topology/snapshots", s.topologyHandler.ListSnapshots)
			fw.GET("/:id/topology/snapshots/:sid", s.topologyHandler.GetSnapshot)
			fw.POST("/:id/topology/snapshots", s.topologyHandler.SaveSnapshot)
			fw.PUT("/:id/topology/layout", s.topologyHandler.SaveLayout)
		}

		// Rules
		if s.rulesHandler != nil {
			fw.GET("/:id/rules", s.rulesHandler.ListRules)
			fw.GET("/:id/rules/:rule_id", s.rulesHandler.GetRule)
			fw.POST("/:id/rules/simulate", s.rulesHandler.SimulateRule)
			fw.GET("/:id/rules/audit", s.rulesHandler.AuditRules)
		}

		// Network
		if s.networkHandler != nil {
			fw.GET("/:id/interfaces", s.networkHandler.ListInterfaces)
			fw.GET("/:id/interfaces/:iface", s.networkHandler.GetInterface)
			fw.GET("/:id/interfaces/:iface/traffic", s.networkHandler.GetInterfaceTraffic)
			fw.GET("/:id/dhcp/leases", s.networkHandler.ListDHCPLeases)
			fw.GET("/:id/arp", s.networkHandler.ListARPEntries)
			fw.GET("/:id/routes", s.networkHandler.ListRoutes)
			fw.GET("/:id/gateways", s.networkHandler.ListGateways)
			fw.GET("/:id/system/status", s.networkHandler.GetSystemStatus)
		}

		// Metrics
		if s.metricsHandler != nil {
			fw.GET("/:id/metrics", s.metricsHandler.GetMetrics)
			fw.GET("/:id/metrics/latest", s.metricsHandler.GetLatestMetrics)
		}
	}

	// WebSocket
	if s.wsHub != nil {
		s.router.GET("/ws/firewalls/:id/metrics", s.wsHub.HandleMetricsWS)
		s.router.GET("/ws/firewalls/:id/events", s.wsHub.HandleEventsWS)
	}
}

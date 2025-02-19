package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) setupRoutes() {
	// Health check
	s.router.GET("/api/v1/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "netforge",
		})
	})

	// API v1 group — handlers will be added as we build them
	// v1 := s.router.Group("/api/v1")
}

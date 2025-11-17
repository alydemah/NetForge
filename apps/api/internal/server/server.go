package server

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/alydemah/netforge/apps/api/internal/config"
	"github.com/alydemah/netforge/apps/api/internal/db"
	"github.com/alydemah/netforge/apps/api/internal/handler"
	"github.com/alydemah/netforge/apps/api/internal/repository"
	"github.com/alydemah/netforge/apps/api/internal/service"
)

type Server struct {
	cfg             *config.Config
	router          *gin.Engine
	firewallHandler *handler.FirewallHandler
	topologyHandler *handler.TopologyHandler
	rulesHandler    *handler.RulesHandler
	networkHandler  *handler.NetworkHandler
	metricsHandler  *handler.MetricsHandler
	wsHub           *handler.WSHub
	poller          *service.Poller
}

func New(cfg *config.Config) (*Server, error) {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	s := &Server{
		cfg:    cfg,
		router: router,
	}

	// Try to connect to database — if it fails we still start
	// but without persistence (useful for dev without docker)
	pgDB, err := db.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Printf("WARNING: could not connect to postgres: %v", err)
		log.Printf("Running in limited mode — no persistence")
		s.setupRoutes()
		return s, nil
	}

	// Try Redis — also non-fatal
	redisClient, err := db.NewRedis(cfg.RedisURL)
	if err != nil {
		log.Printf("WARNING: could not connect to redis: %v", err)
		redisClient = nil
	}

	// Initialize repositories
	fwRepo := repository.NewFirewallRepository(pgDB)
	snapRepo := repository.NewSnapshotRepository(pgDB)
	ruleRepo := repository.NewRuleChangeRepository(pgDB)
	metricsRepo := repository.NewMetricsRepository(pgDB)

	// Initialize services
	fwService := service.NewFirewallService(fwRepo, snapRepo)
	ruleService := service.NewRuleService(fwRepo, ruleRepo)

	// Initialize handlers
	s.firewallHandler = handler.NewFirewallHandler(fwService)
	s.topologyHandler = handler.NewTopologyHandler(fwService, snapRepo)
	s.rulesHandler = handler.NewRulesHandler(fwService, ruleService)
	s.networkHandler = handler.NewNetworkHandler(fwRepo)
	s.metricsHandler = handler.NewMetricsHandler(metricsRepo, fwRepo)
	s.wsHub = handler.NewWSHub()

	// Initialize poller
	pollInterval := time.Duration(cfg.PollInterval) * time.Second
	s.poller = service.NewPoller(fwRepo, metricsRepo, redisClient, pollInterval)

	s.setupRoutes()

	// Start background polling
	go func() {
		ctx := context.Background()
		if err := s.poller.Start(ctx); err != nil {
			log.Printf("poller start error: %v", err)
		}
	}()

	return s, nil
}

func (s *Server) Run() error {
	addr := fmt.Sprintf(":%s", s.cfg.Port)
	return s.router.Run(addr)
}

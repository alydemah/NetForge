package main

import (
	"log"
	"os"

	"github.com/alydemah/netforge/apps/api/internal/config"
	"github.com/alydemah/netforge/apps/api/internal/server"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env if present (ignore error in production)
	_ = godotenv.Load("../../.env")

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("failed to create server: %v", err)
	}

	log.Printf("NetForge API starting on :%s (env=%s)", cfg.Port, cfg.Env)

	if err := srv.Run(); err != nil {
		log.Fatalf("server error: %v", err)
		os.Exit(1)
	}
}

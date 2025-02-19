package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Env            string
	Port           string
	SecretKey      string
	CORSOrigins    string
	DatabaseURL    string
	RedisURL       string
	PollInterval   int
	MetricsInterval int
	EncryptionKey  string
	SnapshotInterval int
	SnapshotMaxCount int
}

func Load() (*Config, error) {
	cfg := &Config{
		Env:              getEnv("APP_ENV", "development"),
		Port:             getEnv("APP_PORT", "8080"),
		SecretKey:        getEnv("APP_SECRET_KEY", "dev-secret-key"),
		CORSOrigins:      getEnv("APP_CORS_ORIGINS", "http://localhost:3000"),
		DatabaseURL:      getEnv("DATABASE_URL", "postgres://netforge:changeme@localhost:5432/netforge?sslmode=disable"),
		RedisURL:         getEnv("REDIS_URL", "redis://localhost:6379/0"),
		PollInterval:     getEnvInt("POLL_INTERVAL", 30),
		MetricsInterval:  getEnvInt("POLL_METRICS_INTERVAL", 5),
		EncryptionKey:    getEnv("ENCRYPTION_KEY", ""),
		SnapshotInterval: getEnvInt("SNAPSHOT_AUTO_INTERVAL", 3600),
		SnapshotMaxCount: getEnvInt("SNAPSHOT_MAX_COUNT", 100),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return fallback
}

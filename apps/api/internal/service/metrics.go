package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/alydemah/netforge/apps/api/internal/model"
	"github.com/alydemah/netforge/apps/api/internal/repository"
)

type MetricsService struct {
	repo  *repository.MetricsRepository
	redis *redis.Client
}

func NewMetricsService(repo *repository.MetricsRepository, redis *redis.Client) *MetricsService {
	return &MetricsService{
		repo:  repo,
		redis: redis,
	}
}

// GetCachedMetrics tries Redis first, falls back to PostgreSQL
func (s *MetricsService) GetCachedMetrics(firewallID uuid.UUID, interfaceName string) (*model.InterfaceMetrics, error) {
	if s.redis != nil {
		key := fmt.Sprintf("metrics:%s:%s", firewallID, interfaceName)
		data, err := s.redis.Get(context.Background(), key).Bytes()
		if err == nil {
			var m model.InterfaceMetrics
			if json.Unmarshal(data, &m) == nil {
				return &m, nil
			}
		}
	}

	return s.repo.GetLatest(firewallID, interfaceName)
}

func (s *MetricsService) GetHistory(firewallID uuid.UUID, interfaceName string, duration time.Duration) ([]model.InterfaceMetrics, error) {
	since := time.Now().Add(-duration)
	return s.repo.GetHistory(firewallID, interfaceName, since)
}

func (s *MetricsService) CleanupOldMetrics(retentionDays int) (int64, error) {
	return s.repo.DeleteOlderThan(retentionDays)
}

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/alydemah/netforge/apps/api/internal/adapter/opnsense"
	"github.com/alydemah/netforge/apps/api/internal/model"
	"github.com/alydemah/netforge/apps/api/internal/repository"
)

type MetricsBroadcaster interface {
	BroadcastMetrics(firewallID string, data interface{})
}

type Poller struct {
	fwRepo      *repository.FirewallRepository
	metricsRepo *repository.MetricsRepository
	redisClient *redis.Client
	broadcaster MetricsBroadcaster
	interval    time.Duration
	stopChans   map[string]chan struct{}
	mu          sync.Mutex
}

func NewPoller(
	fwRepo *repository.FirewallRepository,
	metricsRepo *repository.MetricsRepository,
	redisClient *redis.Client,
	interval time.Duration,
) *Poller {
	return &Poller{
		fwRepo:      fwRepo,
		metricsRepo: metricsRepo,
		redisClient: redisClient,
		interval:    interval,
		stopChans:   make(map[string]chan struct{}),
	}
}

func (p *Poller) SetBroadcaster(b MetricsBroadcaster) {
	p.broadcaster = b
}

// Start begins polling all configured firewalls
func (p *Poller) Start(ctx context.Context) error {
	firewalls, err := p.fwRepo.List()
	if err != nil {
		return fmt.Errorf("listing firewalls for polling: %w", err)
	}

	for _, fw := range firewalls {
		p.startPolling(ctx, fw)
	}

	// Periodically check for new firewalls
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				fws, err := p.fwRepo.List()
				if err != nil {
					log.Printf("poller: error listing firewalls: %v", err)
					continue
				}
				for _, fw := range fws {
					p.mu.Lock()
					if _, exists := p.stopChans[fw.ID.String()]; !exists {
						p.startPolling(ctx, fw)
					}
					p.mu.Unlock()
				}
			}
		}
	}()

	return nil
}

func (p *Poller) startPolling(ctx context.Context, fw model.Firewall) {
	p.mu.Lock()
	defer p.mu.Unlock()

	fwID := fw.ID.String()
	if _, exists := p.stopChans[fwID]; exists {
		return
	}

	stopCh := make(chan struct{})
	p.stopChans[fwID] = stopCh

	interval := time.Duration(fw.PollInterval) * time.Second
	if interval < 5*time.Second {
		interval = 5 * time.Second
	}

	go func() {
		log.Printf("poller: starting poll loop for firewall %s (%s) every %s", fw.Name, fwID, interval)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-stopCh:
				return
			case <-ticker.C:
				p.pollFirewall(fw)
			}
		}
	}()
}

func (p *Poller) pollFirewall(fw model.Firewall) {
	client := opnsense.NewClient(fw.APIURL, fw.APIKey, fw.APISecret, fw.VerifyTLS)

	interfaces, err := client.GetInterfaces()
	if err != nil {
		log.Printf("poller: error fetching interfaces for %s: %v", fw.Name, err)
		errStr := err.Error()
		_ = p.fwRepo.UpdateStatus(fw.ID, model.StatusError, &errStr)
		return
	}

	_ = p.fwRepo.UpdateStatus(fw.ID, model.StatusOnline, nil)

	for _, iface := range interfaces {
		traffic, err := client.GetInterfaceTraffic(iface.Device)
		if err != nil {
			continue
		}

		metrics := &model.InterfaceMetrics{
			FirewallID:    fw.ID,
			InterfaceName: iface.Name,
			BytesIn:       traffic.BytesIn,
			BytesOut:      traffic.BytesOut,
			PacketsIn:     traffic.PacketsIn,
			PacketsOut:    traffic.PacketsOut,
			ErrorsIn:      traffic.ErrorsIn,
			ErrorsOut:     traffic.ErrorsOut,
		}

		if err := p.metricsRepo.Insert(metrics); err != nil {
			log.Printf("poller: error saving metrics for %s/%s: %v", fw.Name, iface.Name, err)
		}

		// Cache in Redis for fast retrieval
		if p.redisClient != nil {
			key := fmt.Sprintf("metrics:%s:%s", fw.ID, iface.Name)
			data, _ := json.Marshal(metrics)
			p.redisClient.Set(context.Background(), key, data, 30*time.Second)
		}
	}
}

func (p *Poller) StopFirewall(firewallID string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if ch, exists := p.stopChans[firewallID]; exists {
		close(ch)
		delete(p.stopChans, firewallID)
	}
}

func (p *Poller) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for id, ch := range p.stopChans {
		close(ch)
		delete(p.stopChans, id)
	}
}

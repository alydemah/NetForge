package service

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/alydemah/netforge/apps/api/internal/adapter"
	"github.com/alydemah/netforge/apps/api/internal/adapter/opnsense"
	"github.com/alydemah/netforge/apps/api/internal/model"
	"github.com/alydemah/netforge/apps/api/internal/repository"
)

type FirewallService struct {
	repo     *repository.FirewallRepository
	snapRepo *repository.SnapshotRepository
}

func NewFirewallService(repo *repository.FirewallRepository, snapRepo *repository.SnapshotRepository) *FirewallService {
	return &FirewallService{
		repo:     repo,
		snapRepo: snapRepo,
	}
}

func (s *FirewallService) Create(input model.CreateFirewallInput) (*model.Firewall, error) {
	fw := &model.Firewall{
		Name:         input.Name,
		Hostname:     input.Hostname,
		APIURL:       input.APIURL,
		APIKey:       input.APIKey,
		APISecret:    input.APISecret,
		FirewallType: "opnsense",
		VerifyTLS:    true,
		PollInterval: 30,
		Status:       model.StatusUnknown,
	}

	if input.FirewallType != "" {
		fw.FirewallType = input.FirewallType
	}
	if input.VerifyTLS != nil {
		fw.VerifyTLS = *input.VerifyTLS
	}
	if input.PollInterval != nil {
		fw.PollInterval = *input.PollInterval
	}

	if fw.Hostname == "" {
		fw.Hostname = fw.APIURL
	}

	if err := s.repo.Create(fw); err != nil {
		return nil, err
	}

	return fw, nil
}

func (s *FirewallService) Get(id uuid.UUID) (*model.Firewall, error) {
	return s.repo.GetByID(id)
}

func (s *FirewallService) List() ([]model.Firewall, error) {
	return s.repo.List()
}

func (s *FirewallService) Update(id uuid.UUID, input model.UpdateFirewallInput) (*model.Firewall, error) {
	fw, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		fw.Name = *input.Name
	}
	if input.Hostname != nil {
		fw.Hostname = *input.Hostname
	}
	if input.APIURL != nil {
		fw.APIURL = *input.APIURL
	}
	if input.APIKey != nil {
		fw.APIKey = *input.APIKey
	}
	if input.APISecret != nil {
		fw.APISecret = *input.APISecret
	}
	if input.VerifyTLS != nil {
		fw.VerifyTLS = *input.VerifyTLS
	}
	if input.PollInterval != nil {
		fw.PollInterval = *input.PollInterval
	}

	if err := s.repo.Update(fw); err != nil {
		return nil, err
	}

	return fw, nil
}

func (s *FirewallService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *FirewallService) TestConnection(id uuid.UUID) (*adapter.ConnectionTestResult, error) {
	fw, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	client := s.getAdapter(fw)
	result, err := client.TestConnection()
	if err != nil {
		errStr := err.Error()
		_ = s.repo.UpdateStatus(id, model.StatusError, &errStr)
		return nil, fmt.Errorf("connection test failed: %w", err)
	}

	_ = s.repo.UpdateStatus(id, model.StatusOnline, nil)
	return result, nil
}

func (s *FirewallService) SyncTopology(id uuid.UUID) (*model.TopologyGraph, *model.TopologySummary, error) {
	fw, err := s.repo.GetByID(id)
	if err != nil {
		return nil, nil, err
	}

	client := s.getAdapter(fw)
	builder := NewTopologyBuilder(client)

	graph, summary, err := builder.BuildTopology(fw.Name)
	if err != nil {
		errStr := err.Error()
		_ = s.repo.UpdateStatus(id, model.StatusError, &errStr)
		return nil, nil, fmt.Errorf("topology sync failed: %w", err)
	}

	// Save snapshot
	graphJSON, _ := json.Marshal(graph)
	summaryJSON, _ := json.Marshal(summary)

	snap := &model.TopologySnapshot{
		FirewallID: id,
		Graph:      graphJSON,
		Summary:    summaryJSON,
		AutoSaved:  true,
	}
	if err := s.snapRepo.Create(snap); err != nil {
		// Log but don't fail — we still have the topology data
		fmt.Printf("warning: failed to save topology snapshot: %v\n", err)
	}

	_ = s.repo.UpdateStatus(id, model.StatusOnline, nil)
	return graph, summary, nil
}

func (s *FirewallService) getAdapter(fw *model.Firewall) adapter.FirewallAdapter {
	switch fw.FirewallType {
	case "opnsense":
		return opnsense.NewClient(fw.APIURL, fw.APIKey, fw.APISecret, fw.VerifyTLS)
	default:
		// Default to OPNsense
		return opnsense.NewClient(fw.APIURL, fw.APIKey, fw.APISecret, fw.VerifyTLS)
	}
}

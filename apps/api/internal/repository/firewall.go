package repository

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/alydemah/netforge/apps/api/internal/model"
)

type FirewallRepository struct {
	db *sqlx.DB
}

func NewFirewallRepository(db *sqlx.DB) *FirewallRepository {
	return &FirewallRepository{db: db}
}

func (r *FirewallRepository) Create(fw *model.Firewall) error {
	query := `
		INSERT INTO firewalls (id, name, hostname, api_url, api_key, api_secret, firewall_type, verify_tls, poll_interval, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

	fw.ID = uuid.New()
	fw.CreatedAt = time.Now()
	fw.UpdatedAt = time.Now()

	_, err := r.db.Exec(query,
		fw.ID, fw.Name, fw.Hostname, fw.APIURL,
		fw.APIKey, fw.APISecret, fw.FirewallType,
		fw.VerifyTLS, fw.PollInterval, fw.Status,
		fw.CreatedAt, fw.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("inserting firewall: %w", err)
	}
	return nil
}

func (r *FirewallRepository) GetByID(id uuid.UUID) (*model.Firewall, error) {
	var fw model.Firewall
	err := r.db.Get(&fw, "SELECT * FROM firewalls WHERE id = $1", id)
	if err != nil {
		return nil, fmt.Errorf("getting firewall %s: %w", id, err)
	}
	return &fw, nil
}

func (r *FirewallRepository) List() ([]model.Firewall, error) {
	var firewalls []model.Firewall
	err := r.db.Select(&firewalls, "SELECT * FROM firewalls ORDER BY created_at DESC")
	if err != nil {
		return nil, fmt.Errorf("listing firewalls: %w", err)
	}
	return firewalls, nil
}

func (r *FirewallRepository) Update(fw *model.Firewall) error {
	fw.UpdatedAt = time.Now()
	query := `
		UPDATE firewalls SET
			name = $1, hostname = $2, api_url = $3, api_key = $4,
			api_secret = $5, verify_tls = $6, poll_interval = $7,
			status = $8, last_sync_at = $9, last_error = $10, updated_at = $11
		WHERE id = $12`

	_, err := r.db.Exec(query,
		fw.Name, fw.Hostname, fw.APIURL, fw.APIKey,
		fw.APISecret, fw.VerifyTLS, fw.PollInterval,
		fw.Status, fw.LastSyncAt, fw.LastError, fw.UpdatedAt,
		fw.ID,
	)
	if err != nil {
		return fmt.Errorf("updating firewall %s: %w", fw.ID, err)
	}
	return nil
}

func (r *FirewallRepository) Delete(id uuid.UUID) error {
	_, err := r.db.Exec("DELETE FROM firewalls WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("deleting firewall %s: %w", id, err)
	}
	return nil
}

func (r *FirewallRepository) UpdateStatus(id uuid.UUID, status model.FirewallStatus, lastError *string) error {
	now := time.Now()
	query := `UPDATE firewalls SET status = $1, last_error = $2, last_sync_at = $3, updated_at = $4 WHERE id = $5`
	_, err := r.db.Exec(query, status, lastError, now, now, id)
	if err != nil {
		return fmt.Errorf("updating firewall status: %w", err)
	}
	return nil
}

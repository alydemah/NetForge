package repository

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/alydemah/netforge/apps/api/internal/model"
)

type MetricsRepository struct {
	db *sqlx.DB
}

func NewMetricsRepository(db *sqlx.DB) *MetricsRepository {
	return &MetricsRepository{db: db}
}

func (r *MetricsRepository) Insert(m *model.InterfaceMetrics) error {
	query := `
		INSERT INTO interface_metrics (firewall_id, interface_name, bytes_in, bytes_out, packets_in, packets_out, errors_in, errors_out, recorded_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := r.db.Exec(query,
		m.FirewallID, m.InterfaceName,
		m.BytesIn, m.BytesOut,
		m.PacketsIn, m.PacketsOut,
		m.ErrorsIn, m.ErrorsOut,
		time.Now(),
	)
	if err != nil {
		return fmt.Errorf("inserting metrics: %w", err)
	}
	return nil
}

func (r *MetricsRepository) GetLatest(firewallID uuid.UUID, interfaceName string) (*model.InterfaceMetrics, error) {
	var m model.InterfaceMetrics
	err := r.db.Get(&m,
		`SELECT * FROM interface_metrics
		 WHERE firewall_id = $1 AND interface_name = $2
		 ORDER BY recorded_at DESC LIMIT 1`,
		firewallID, interfaceName,
	)
	if err != nil {
		return nil, fmt.Errorf("getting latest metrics: %w", err)
	}
	return &m, nil
}

func (r *MetricsRepository) GetHistory(firewallID uuid.UUID, interfaceName string, since time.Time) ([]model.InterfaceMetrics, error) {
	var metrics []model.InterfaceMetrics
	err := r.db.Select(&metrics,
		`SELECT * FROM interface_metrics
		 WHERE firewall_id = $1 AND interface_name = $2 AND recorded_at >= $3
		 ORDER BY recorded_at ASC`,
		firewallID, interfaceName, since,
	)
	if err != nil {
		return nil, fmt.Errorf("getting metrics history: %w", err)
	}
	return metrics, nil
}

func (r *MetricsRepository) DeleteOlderThan(days int) (int64, error) {
	cutoff := time.Now().AddDate(0, 0, -days)
	result, err := r.db.Exec("DELETE FROM interface_metrics WHERE recorded_at < $1", cutoff)
	if err != nil {
		return 0, fmt.Errorf("deleting old metrics: %w", err)
	}
	return result.RowsAffected()
}

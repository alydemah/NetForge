package repository

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/alydemah/netforge/apps/api/internal/model"
)

type RuleChangeRepository struct {
	db *sqlx.DB
}

func NewRuleChangeRepository(db *sqlx.DB) *RuleChangeRepository {
	return &RuleChangeRepository{db: db}
}

func (r *RuleChangeRepository) Create(change *model.RuleChange) error {
	change.ID = uuid.New()
	change.CreatedAt = time.Now()

	query := `
		INSERT INTO rule_changes (id, firewall_id, action, rule_data, previous_data, simulation_id, applied, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.db.Exec(query,
		change.ID, change.FirewallID, change.Action,
		change.RuleData, change.PreviousData,
		change.SimulationID, change.Applied, change.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("inserting rule change: %w", err)
	}
	return nil
}

func (r *RuleChangeRepository) ListByFirewall(firewallID uuid.UUID, limit int) ([]model.RuleChange, error) {
	if limit <= 0 {
		limit = 100
	}
	var changes []model.RuleChange
	err := r.db.Select(&changes,
		"SELECT * FROM rule_changes WHERE firewall_id = $1 ORDER BY created_at DESC LIMIT $2",
		firewallID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("listing rule changes: %w", err)
	}
	return changes, nil
}

func (r *RuleChangeRepository) MarkApplied(id uuid.UUID, appliedBy string) error {
	now := time.Now()
	_, err := r.db.Exec(
		"UPDATE rule_changes SET applied = true, applied_at = $1, applied_by = $2 WHERE id = $3",
		now, appliedBy, id,
	)
	if err != nil {
		return fmt.Errorf("marking rule change applied: %w", err)
	}
	return nil
}

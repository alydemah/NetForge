package repository

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/alydemah/netforge/apps/api/internal/model"
)

type SnapshotRepository struct {
	db *sqlx.DB
}

func NewSnapshotRepository(db *sqlx.DB) *SnapshotRepository {
	return &SnapshotRepository{db: db}
}

func (r *SnapshotRepository) Create(snap *model.TopologySnapshot) error {
	snap.ID = uuid.New()
	snap.CreatedAt = time.Now()

	query := `
		INSERT INTO topology_snapshots (id, firewall_id, graph, summary, node_positions, label, auto_saved, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.db.Exec(query,
		snap.ID, snap.FirewallID, snap.Graph, snap.Summary,
		snap.NodePositions, snap.Label, snap.AutoSaved, snap.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("inserting snapshot: %w", err)
	}
	return nil
}

func (r *SnapshotRepository) GetByID(id uuid.UUID) (*model.TopologySnapshot, error) {
	var snap model.TopologySnapshot
	err := r.db.Get(&snap, "SELECT * FROM topology_snapshots WHERE id = $1", id)
	if err != nil {
		return nil, fmt.Errorf("getting snapshot %s: %w", id, err)
	}
	return &snap, nil
}

func (r *SnapshotRepository) ListByFirewall(firewallID uuid.UUID, limit int) ([]model.TopologySnapshot, error) {
	if limit <= 0 {
		limit = 50
	}
	var snapshots []model.TopologySnapshot
	err := r.db.Select(&snapshots,
		"SELECT * FROM topology_snapshots WHERE firewall_id = $1 ORDER BY created_at DESC LIMIT $2",
		firewallID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("listing snapshots: %w", err)
	}
	return snapshots, nil
}

func (r *SnapshotRepository) GetLatest(firewallID uuid.UUID) (*model.TopologySnapshot, error) {
	var snap model.TopologySnapshot
	err := r.db.Get(&snap,
		"SELECT * FROM topology_snapshots WHERE firewall_id = $1 ORDER BY created_at DESC LIMIT 1",
		firewallID,
	)
	if err != nil {
		return nil, fmt.Errorf("getting latest snapshot: %w", err)
	}
	return &snap, nil
}

func (r *SnapshotRepository) SaveNodePositions(id uuid.UUID, positions json.RawMessage) error {
	_, err := r.db.Exec(
		"UPDATE topology_snapshots SET node_positions = $1 WHERE id = $2",
		positions, id,
	)
	if err != nil {
		return fmt.Errorf("saving node positions: %w", err)
	}
	return nil
}

func (r *SnapshotRepository) DeleteOlderThan(firewallID uuid.UUID, keepCount int) error {
	query := `
		DELETE FROM topology_snapshots
		WHERE firewall_id = $1 AND auto_saved = true AND id NOT IN (
			SELECT id FROM topology_snapshots
			WHERE firewall_id = $1
			ORDER BY created_at DESC LIMIT $2
		)`
	_, err := r.db.Exec(query, firewallID, keepCount)
	if err != nil {
		return fmt.Errorf("cleaning old snapshots: %w", err)
	}
	return nil
}

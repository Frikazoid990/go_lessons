package postgres

import (
	"context"
	"database/sql"
	"fmt"

	inventoryinterfaces "example.com/inventory-agent-api/internal/application/inventory/interfaces"
	domaininventory "example.com/inventory-agent-api/internal/domain/inventory"
)

type InventoryRepository struct {
	db *sql.DB
}

func NewInventoryRepository(db *sql.DB) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) Save(ctx context.Context, snapshot domaininventory.Snapshot) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin inventory transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO inventory.snapshots (agent_id, category, payload)
		 VALUES ($1, $2, $3)`,
		string(snapshot.AgentID),
		string(snapshot.Category),
		snapshot.Payload,
	)
	if err != nil {
		return fmt.Errorf("insert inventory snapshot: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit inventory transaction: %w", err)
	}
	return nil
}

var _ inventoryinterfaces.SnapshotRepository = (*InventoryRepository)(nil)

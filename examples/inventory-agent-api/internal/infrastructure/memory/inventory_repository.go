package memory

import (
	"context"
	"sync"

	inventoryinterfaces "example.com/inventory-agent-api/internal/application/inventory/interfaces"
	domaininventory "example.com/inventory-agent-api/internal/domain/inventory"
)

type InventoryRepository struct {
	mu        sync.Mutex
	snapshots []domaininventory.Snapshot
}

func NewInventoryRepository() *InventoryRepository {
	return &InventoryRepository{}
}

func (r *InventoryRepository) Save(ctx context.Context, snapshot domaininventory.Snapshot) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.snapshots = append(r.snapshots, snapshot)
	return nil
}

var _ inventoryinterfaces.SnapshotRepository = (*InventoryRepository)(nil)

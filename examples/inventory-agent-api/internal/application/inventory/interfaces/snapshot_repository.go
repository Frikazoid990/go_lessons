package interfaces

import (
	"context"

	domaininventory "example.com/inventory-agent-api/internal/domain/inventory"
)

// SnapshotRepository is the storage port required by the receive use case.
type SnapshotRepository interface {
	Save(ctx context.Context, snapshot domaininventory.Snapshot) error
}

package interfaces

import "context"

// InventoryReceiver is the input port used by HTTP and other delivery adapters.
type InventoryReceiver interface {
	Receive(ctx context.Context, command ReceiveCommand) error
}

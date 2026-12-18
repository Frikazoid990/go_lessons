package services

import (
	"context"
	"errors"

	applicationinventory "example.com/inventory-agent-api/internal/application/inventory"
	inventoryinterfaces "example.com/inventory-agent-api/internal/application/inventory/interfaces"
	"example.com/inventory-agent-api/internal/domain/agent"
	domaininventory "example.com/inventory-agent-api/internal/domain/inventory"
)

type ReceiveService struct {
	repository inventoryinterfaces.SnapshotRepository
}

func NewReceiveService(repository inventoryinterfaces.SnapshotRepository) *ReceiveService {
	return &ReceiveService{repository: repository}
}

func (s *ReceiveService) Receive(ctx context.Context, command inventoryinterfaces.ReceiveCommand) error {
	agentID, err := agent.ParseID(command.AgentID)
	if errors.Is(err, agent.ErrInvalidID) {
		return applicationinventory.ErrInvalidAgentID
	}
	if err != nil {
		return err
	}

	category, err := domaininventory.ParseCategory(command.Category)
	if errors.Is(err, domaininventory.ErrInvalidCategory) {
		return applicationinventory.ErrInvalidCategory
	}
	if err != nil {
		return err
	}

	snapshot, err := domaininventory.NewSnapshot(agentID, category, command.Payload)
	if errors.Is(err, domaininventory.ErrEmptyPayload) {
		return applicationinventory.ErrEmptyPayload
	}
	if err != nil {
		return err
	}

	return s.repository.Save(ctx, snapshot)
}

var _ inventoryinterfaces.InventoryReceiver = (*ReceiveService)(nil)

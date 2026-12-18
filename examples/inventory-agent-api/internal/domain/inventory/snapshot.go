package inventory

import (
	"errors"

	"example.com/inventory-agent-api/internal/domain/agent"
)

var ErrEmptyPayload = errors.New("inventory payload is empty")

type Snapshot struct {
	AgentID  agent.ID
	Category Category
	Payload  []byte
}

func NewSnapshot(agentID agent.ID, category Category, payload []byte) (Snapshot, error) {
	if len(payload) == 0 {
		return Snapshot{}, ErrEmptyPayload
	}

	return Snapshot{
		AgentID:  agentID,
		Category: category,
		Payload:  append([]byte(nil), payload...),
	}, nil
}

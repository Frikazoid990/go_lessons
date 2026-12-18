package inventory

import "encoding/json"

type ReceiveRequest struct {
	AgentID  string          `json:"agent_id"`
	Category string          `json:"category"`
	Payload  json.RawMessage `json:"payload"`
}

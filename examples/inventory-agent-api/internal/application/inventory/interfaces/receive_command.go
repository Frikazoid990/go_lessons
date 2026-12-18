package interfaces

type ReceiveCommand struct {
	AgentID  string
	Category string
	Payload  []byte
}

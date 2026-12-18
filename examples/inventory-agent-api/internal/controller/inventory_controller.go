package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	applicationinventory "example.com/inventory-agent-api/internal/application/inventory"
	inventoryinterfaces "example.com/inventory-agent-api/internal/application/inventory/interfaces"
	dtoinventory "example.com/inventory-agent-api/internal/controller/dto/inventory"
)

type InventoryController struct {
	receiver inventoryinterfaces.InventoryReceiver
}

func NewInventoryController(receiver inventoryinterfaces.InventoryReceiver) *InventoryController {
	return &InventoryController{receiver: receiver}
}

func (c *InventoryController) Receive(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var request dtoinventory.ReceiveRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "invalid JSON request", http.StatusBadRequest)
		return
	}

	err := c.receiver.Receive(r.Context(), inventoryinterfaces.ReceiveCommand{
		AgentID:  request.AgentID,
		Category: request.Category,
		Payload:  request.Payload,
	})
	switch {
	case errors.Is(err, applicationinventory.ErrInvalidAgentID),
		errors.Is(err, applicationinventory.ErrInvalidCategory),
		errors.Is(err, applicationinventory.ErrEmptyPayload):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case err != nil:
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(dtoinventory.ReceiveResponse{Status: "accepted"})
}

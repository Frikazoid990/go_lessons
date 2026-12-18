package app

import (
	"net/http"

	inventoryinterfaces "example.com/inventory-agent-api/internal/application/inventory/interfaces"
	inventoryservices "example.com/inventory-agent-api/internal/application/inventory/services"
	"example.com/inventory-agent-api/internal/controller"
)

func NewHTTPHandler(repository inventoryinterfaces.SnapshotRepository) http.Handler {
	receiver := inventoryservices.NewReceiveService(repository)
	inventoryController := controller.NewInventoryController(receiver)

	mux := http.NewServeMux()
	controller.RegisterRoutes(mux, inventoryController)
	return mux
}

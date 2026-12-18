package controller

import "net/http"

func RegisterRoutes(mux *http.ServeMux, inventoryController *InventoryController) {
	mux.HandleFunc("POST /agent/v1/inventory", inventoryController.Receive)
}

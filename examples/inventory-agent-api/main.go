package main

import (
	"log"

	"example.com/inventory-agent-api/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

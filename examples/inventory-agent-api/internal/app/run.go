package app

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"example.com/inventory-agent-api/internal/infrastructure/memory"
)

// Run собирает граф зависимостей, запускает HTTP-сервер и останавливает его,
// когда процесс получает сигнал прерывания.
func Run() error {
	server := &http.Server{
		Addr:    ":8080",
		Handler: NewHTTPHandler(memory.NewInventoryRepository()),
	}

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)

	serverErrors := make(chan error, 1)
	go func() {
		log.Println("listening on http://localhost:8080")
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-interrupt:
		shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownContext)
	}
}

package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ad2ien/md-tasks-progress-badge/internal/server"
)

func main() {
	// Use PORT environment variable, or default to 1983
	port := "1983"
	if envPort := os.Getenv("PORT"); envPort != "" {
		port = envPort
	}

	// Channel to receive OS signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	serv :=	server.Serve(port)

	// Wait for interrupt signal
	<-sigChan
	log.Println("\nShutting down server...")

	// Graceful shutdown with 5-second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := serv.Shutdown(ctx); err != nil {
		log.Fatalf("server.Shutdown: %v\n", err)
	}

	log.Println("Server stopped")
}

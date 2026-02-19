// cmd/app/main.go
package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"review-service/internal/application"
)

func main() {
	app, err := application.New()
	if err != nil {
		log.Fatalf("Failed to create app: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx); err != nil {
		log.Fatalf("App runtime error: %v", err)
	}
}

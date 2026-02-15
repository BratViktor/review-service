package main

import (
	"log"

	"review-service/internal/application"
)

func main() {

	application, err := app.New()
	if err != nil {
		log.Fatalf("Failed to create app: %v", err)
	}

	if err := application.Run(); err != nil {
		log.Fatalf("App error: %v", err)
	}
}

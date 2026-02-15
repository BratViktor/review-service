package main

import (
	"go.uber.org/zap"
	"log"

	"review-service/internal/application"
	"review-service/internal/config"
	"review-service/internal/logger"
	"review-service/internal/shutdown"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	logger, err := logger.NewLogger(cfg)
	if err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Sync()

	ctx, stop := shutdown.Setup()
	defer stop()

	application, err := app.New(cfg, logger)
	if err != nil {
		logger.Fatal("Failed to create application", zap.Error(err))
	}
	defer application.Stop()

	logger.Info("Starting application")
	if err := application.Start(ctx); err != nil {
		logger.Fatal("Application error", zap.Error(err))
	}
}

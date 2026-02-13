package main

import (
	"context"
	"github.com/joho/godotenv"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"telegram-bot-service/internal/bot"
	"telegram-bot-service/internal/config"
	"telegram-bot-service/internal/postgres"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system environment")
	}
	cfg, err := config.Load()

	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	dsn := postgres.BuildDSN(cfg)

	if err := postgres.RunMigrations(dsn, "migrations"); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		log.Fatalf("Failed to connect to db: %v", err)
	}
	defer pool.Close()

	tgBot, err := bot.New(cfg.BotToken, pool)
	if err != nil {
		log.Fatalf("Failed to init telegram bot: %v", err)
	}

	errChan := make(chan error, 1)

	log.Println("Service started")
	go func() {
		if err := tgBot.Start(ctx); err != nil {
			errChan <- err
		}
	}()

	select {
	case <-sigChan:
		log.Println("Received shutdown signal")
		cancel()

		time.Sleep(5 * time.Second)
		log.Println("Service stopped gracefully")

	case err := <-errChan:
		log.Fatalf("Bot error: %v", err)
	}
}

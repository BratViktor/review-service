package application

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"review-service/internal/bot"
	"review-service/internal/config"
)

// вынести структуру
type App struct {
	cfg  *config.Config
	log  *zap.Logger
	bot  *bot.Bot
	pool *pgxpool.Pool
}

func (a *App) Run(ctx context.Context) error {
	a.log.Info("Starting application")

	errChan := make(chan error, 1)

	go func() {
		if err := a.bot.Start(ctx); err != nil {
			errChan <- fmt.Errorf("bot runtime error: %w", err)
		}
	}()

	select {
	case <-ctx.Done():
		a.log.Info("Received shutdown signal")

		a.log.Info("Application stopped gracefully")
		return nil
	case err := <-errChan:
		a.log.Error("Bot error", zap.Error(err))
		return fmt.Errorf("application error: %w", err)
	}
}

func (a *App) Stop() {
	a.log.Info("Stopping application")
	if a.pool != nil {
		a.pool.Close()
		a.log.Info("Database connection closed")
	}
	a.log.Sync()
}

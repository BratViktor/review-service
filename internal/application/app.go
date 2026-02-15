package app

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"review-service/internal/bot"
	"review-service/internal/config"
	"review-service/internal/logger"
	"review-service/internal/postgres"
	"review-service/internal/shutdown"
)

type App struct {
	cfg  *config.Config
	log  *zap.Logger
	bot  *bot.Bot
	pool *pgxpool.Pool
}

func New() (*App, error) {

	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	log, err := logger.NewLogger(cfg)
	if err != nil {
		return nil, fmt.Errorf("create logger: %w", err)
	}

	dsn := postgres.BuildDSN(cfg)

	if err := postgres.RunMigrations(dsn, "migrations"); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}
	log.Info("Migrations applied")

	pool, err := postgres.NewPool(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	log.Info("Database connected")

	tgBot, err := bot.New(cfg.BotToken, pool)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("initialize bot: %w", err)
	}
	log.Info("Bot initialized")

	return &App{
		cfg:  cfg,
		log:  log,
		bot:  tgBot,
		pool: pool,
	}, nil
}

func (a *App) Run() error {
	
	ctx, stop := shutdown.Setup()
	defer stop()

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
		time.Sleep(5 * time.Second)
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

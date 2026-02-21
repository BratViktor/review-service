package application

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"

	"go.uber.org/zap"

	"review-service/internal/bot"
	"review-service/internal/config"
	"review-service/internal/logger"
	"review-service/internal/postgres"
)

type App struct {
	cfg    *config.Config
	logger *zap.Logger
	bot    *bot.Bot
	pool   *pgxpool.Pool
}

func New(ctx context.Context) (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	log, err := logger.NewLogger(cfg)
	if err != nil {
		return nil, fmt.Errorf("create logger: %w", err)
	}

	pool, err := postgres.NewPool(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect to db: %w", err)
	}
	log.Info("database connected")

	if err := postgres.RunMigrations(ctx, cfg.GetDBDSN(), "migrations"); err != nil {
		pool.Close()
		return nil, fmt.Errorf("run migrations: %w", err)

	}
	log.Info("migrations applied")
	tgBot, err := bot.New(cfg.Bot.Token, pool, log)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("create bot: %w", err)
	}
	log.Info("bot initialized")

	return &App{
		cfg:    cfg,
		logger: log,
		bot:    tgBot,
		pool:   pool,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	go func() {
		if err := a.bot.Start(ctx); err != nil {
			a.logger.Error("bot stopped with error", zap.Error(err))
		}
	}()

	<-ctx.Done()

	a.logger.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.cfg.ShutdownTimeout)
	defer cancel()

	a.pool.Close()

	<-shutdownCtx.Done()

	a.logger.Info("service stopped")
	return nil
}

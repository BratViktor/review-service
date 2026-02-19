package application

import (
	"context"
	"fmt"
	"review-service/internal/bot"
	"review-service/internal/config"
	"review-service/internal/logger"
	"review-service/internal/postgres"
)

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

	pool, err := postgres.NewPool(context.Background(), dsn, cfg.DBMaxConns)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	log.Info("Database connected")

	tgBot, err := bot.New(cfg.BotToken, pool, log)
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

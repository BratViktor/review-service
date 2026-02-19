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

func New() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	log, err := logger.NewLogger(cfg)
	if err != nil {
		return nil, fmt.Errorf("create logger: %w", err)
	}

	// Миграции
	if err := postgres.RunMigrations(cfg.GetDBDSN(), "migrations"); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}
	log.Info("migrations applied")

	// Подключение к БД – NewPool теперь принимает конфиг и сам строит DSN
	pool, err := postgres.NewPool(context.Background(), cfg)
	if err != nil {
		return nil, fmt.Errorf("connect to db: %w", err)
	}
	log.Info("database connected")

	tgBot, err := bot.New(cfg.BotToken, pool, log)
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
	a.logger.Info("starting application")

	errChan := make(chan error, 1)

	go func() {
		if err := a.bot.Start(ctx); err != nil {
			errChan <- fmt.Errorf("bot runtime error: %w", err)
		}
	}()

	select {
	case <-ctx.Done():
		a.logger.Info("received shutdown signal, stopping...")
		a.pool.Close()
		a.logger.Info("application stopped gracefully")
		return nil
	case err := <-errChan:
		a.logger.Error("bot error", zap.Error(err))
		a.pool.Close()
		return fmt.Errorf("application error: %w", err)
	}
}

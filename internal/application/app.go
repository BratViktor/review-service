package app

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"review-service/internal/bot"
	"review-service/internal/config"
	"review-service/internal/postgres"
)

type App struct {
	cfg  *config.Config
	log  *zap.Logger
	bot  *bot.Bot
	pool *pgxpool.Pool
}

func New(cfg *config.Config, log *zap.Logger) (*App, error) {
	// Подключение к БД
	dsn := postgres.BuildDSN(cfg)
	pool, err := postgres.NewPool(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	// Миграции
	if err := postgres.RunMigrations(dsn, "migrations"); err != nil {
		pool.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	// Инициализация бота
	tgBot, err := bot.New(cfg.BotToken, pool)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("initialize bot: %w", err)
	}

	return &App{
		cfg:  cfg,
		log:  log,
		bot:  tgBot,
		pool: pool,
	}, nil
}

func (a *App) Start(ctx context.Context) error {
	a.log.Info("Starting application")

	// Канал для ошибок
	errChan := make(chan error, 1)

	// Запускаем бота в горутине
	go func() {
		if err := a.bot.Start(ctx); err != nil {
			errChan <- fmt.Errorf("bot runtime error: %w", err)
		}
	}()

	// Ожидаем либо сигнал контекста, либо ошибку
	select {
	case <-ctx.Done():
		a.log.Info("Received shutdown signal")
		// Даем время на завершение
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
	}
}

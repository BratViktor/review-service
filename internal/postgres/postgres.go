package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"review-service/internal/config"
)

// BuildDSN собирает DSN из конфига
func BuildDSN(cfg *config.Config) string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSSLMode)
}

// NewPool создаёт пул соединений с БД, используя конфиг
func NewPool(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	// 1. Собираем DSN
	dsn := BuildDSN(cfg) // или cfg.GetDBDSN(), если такой метод есть

	// 2. Парсим конфигурацию пула
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse dsn: %w", err)
	}

	// 3. Устанавливаем максимальное количество соединений
	poolConfig.MaxConns = int32(cfg.DBMaxConns)

	// 4. Создаём пул
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	// 5. Проверяем соединение (ping)
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pool, nil
}

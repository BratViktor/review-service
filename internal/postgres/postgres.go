package postgres

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

func BuildDSN(host, port, user, password, dbname, sslmode string) string {
	return fmt.Sprintf(
		"postgres:user=%s password=%s host=%s port=%s dbanme=%s sslmode=%s",
		user,
		password,
		host,
		port,
		dbname,
		sslmode,
	)
}
func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	cfg.MaxConns = 10

	ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return pgxpool.NewWithConfig(ctxTimeout, cfg)

}

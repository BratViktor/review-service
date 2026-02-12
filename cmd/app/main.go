package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"telegram-bot-service/internal/config"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"telegram-bot-service/internal/bot"
	"telegram-bot-service/internal/postgres"
)

func main() {
	cfg := config.Load()
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dsn := postgres.BuildDSN(
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSL_MODE"),
	)

	if err := postgres.RunMigrations(dsn, "migrations"); err != nil {
		log.Fatal().Err(err).Msg("failed to run migrations")
	}

	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to db")
	}
	defer pool.Close()

	tgBot, err := bot.New(cfg.BotToken, pool)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to init telegram bot")
	}

	log.Info().Msg("service started")

	if err := tgBot.Start(ctx); err != nil {
		log.Fatal().Err(err).Msg("bot stopped with error")
	}

	log.Info().Msg("service stopped gracefully")
}

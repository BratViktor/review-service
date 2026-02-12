package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/lib/pq"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"telegram-bot-service/internal/bot"
	"telegram-bot-service/internal/postgres"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.New(
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSL_MODE"),
	)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to db")
	}
	defer db.Close()

	if err := postgres.RunMigrations(db, "migrations"); err != nil {
		log.Fatal().Err(err).Msg("failed to run migrations")
	}

	tgBot, err := bot.New(os.Getenv("BOT_TOKEN"), db)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to init telegram bot")
	}

	log.Info().Msg("service started")

	if err := tgBot.Start(ctx); err != nil {
		log.Fatal().Err(err).Msg("bot stopped with error")
	}

	log.Info().Msg("service stopped gracefully")
}

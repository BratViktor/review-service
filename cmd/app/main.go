package main

import (
	"context"
	"database/sql"
	"os"
	"os/signal"
	"syscall"
	"time"

	"telegram-bot-service/internal/config"
	"telegram-bot-service/internal/logger"
	"telegram-bot-service/internal/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	log := logger.New()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	log.Info().Msg("starting telegram-bot-service")

	dsn := "postgres://" +
		cfg.DBUser + ":" +
		cfg.DBPassword + "@" +
		cfg.DBHost + ":" +
		cfg.DBPort + "/" +
		cfg.DBName +
		"?sslmode=" + cfg.DBSSLMode

	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to open db")
	}
	defer sqlDB.Close()

	if err := sqlDB.PingContext(ctx); err != nil {
		log.Fatal().Err(err).Msg("failed to ping db")
	}

	defer sqlDB.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal().Err(err).Msg("failed to set goose dialect")
	}

	if err := goose.Up(sqlDB, "migrations"); err != nil {
		log.Fatal().Err(err).Msg("failed to apply migrations")
	}

	log.Info().Msg("migrations applied")

	pool, err := repository.NewPool(
		ctx,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
		cfg.DBMaxConn,
		cfg.DBTimeout,
	)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect db")
	}
	defer pool.Close()

	log.Info().Msg("database connected")

	// Telegram bot
	bot, err := tgbotapi.NewBotAPI(cfg.BOTToken)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to init telegram bot")
	}

	log.Info().
		Str("bot_username", bot.Self.UserName).
		Msg("telegram bot started")

	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 30

	updates := bot.GetUpdatesChan(updateConfig)

	go func() {
		for {
			select {
			case update := <-updates:
				if update.Message == nil {
					continue
				}

				if update.Message.IsCommand() && update.Message.Command() == "start" {
					msg := tgbotapi.NewMessage(
						update.Message.Chat.ID,
						"👋 Добро пожаловать! Бот работает.",
					)

					if _, err := bot.Send(msg); err != nil {
						log.Error().Err(err).Msg("failed to send message")
					}
				}

			case <-ctx.Done():
				log.Info().Msg("telegram handler stopped")
				return
			}
		}
	}()

	<-ctx.Done()

	log.Info().Msg("shutting down service")
	time.Sleep(2 * time.Second)
	log.Info().Msg("service stopped")
}

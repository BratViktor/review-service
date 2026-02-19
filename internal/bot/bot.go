package bot

import (
	"context"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"review-service/internal/bot/handlers"
)

type Bot struct {
	api    *tgbotapi.BotAPI
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func New(token string, pool *pgxpool.Pool, logger *zap.Logger) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("create bot: %w", err)
	}

	logger.Info("bot authorized", zap.String("username", api.Self.UserName))

	return &Bot{
		api:    api,
		pool:   pool,
		logger: logger,
	}, nil
}

func (b *Bot) Start(ctx context.Context) error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)
	b.logger.Info("bot started listening")

	for {
		select {
		case <-ctx.Done():
			b.logger.Info("bot stopping...")
			return nil

		case update := <-updates:
			if update.Message == nil || !update.Message.IsCommand() {
				continue
			}

			switch update.Message.Command() {
			case "start":

				if err := handlers.HandleStart(ctx, b.api, b.pool, b.logger, update.Message); err != nil {
					b.logger.Error("start handler failed",
						zap.Error(err),
						zap.Int64("user_id", int64(update.Message.From.ID)),
					)
				}
			}
		}
	}
}

package bot

import (
	"context"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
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
	b.logger.Info("bot started")

	for {
		select {
		case <-ctx.Done():
			b.logger.Info("bot stopping...")
			return nil
		case update := <-updates:
			if update.Message == nil || !update.Message.IsCommand() {
				continue
			}
			// Обработка команд прямо здесь, без отдельного хендлера
			switch update.Message.Command() {
			case "start":
				b.handleStart(ctx, update.Message)
			}
		}
	}
}

// handleStart – логика команды /start (раньше была в handlers/start.go)
func (b *Bot) handleStart(ctx context.Context, msg *tgbotapi.Message) {
	const query = `INSERT INTO users (telegram_id, telegram_chat_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	_, err := b.pool.Exec(ctx, query, msg.From.ID, msg.Chat.ID)
	if err != nil {
		b.logger.Error("failed to save user", zap.Error(err))
		b.sendMessage(msg.Chat.ID, "Ошибка регистрации. Попробуйте позже.")
		return
	}
	b.logger.Info("user registered", zap.Int64("telegram_id", msg.From.ID))
	b.sendMessage(msg.Chat.ID, "Привет! Твоя регистрация прошла успешно.")
}

func (b *Bot) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := b.api.Send(msg); err != nil {
		b.logger.Error("failed to send message", zap.Error(err))
	}
}

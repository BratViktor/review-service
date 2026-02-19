package handlers

import (
	"context"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func HandleStart(ctx context.Context, botAPI *tgbotapi.BotAPI, pool *pgxpool.Pool, logger *zap.Logger, msg *tgbotapi.Message) error {
	// const
	const query = `INSERT INTO users (telegram_id, telegram_chat_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`

	_, err := pool.Exec(ctx, query, msg.From.ID, msg.Chat.ID)
	if err != nil {
		logger.Error("failed to save user", zap.Error(err))

		reply := tgbotapi.NewMessage(msg.Chat.ID, "Ошибка регистрации. Попробуйте позже.")
		if _, err := botAPI.Send(reply); err != nil {
			return fmt.Errorf("send error: %w", err)
		}
		return fmt.Errorf("save user: %w", err)
	}

	logger.Info("user registered",
		zap.Int64("telegram_id", msg.From.ID),
		zap.Int64("chat_id", msg.Chat.ID),
	)

	reply := tgbotapi.NewMessage(msg.Chat.ID, "Привет! Твоя регистрация прошла успешно.")
	if _, err := botAPI.Send(reply); err != nil {
		return fmt.Errorf("send success: %w", err)
	}

	return nil
}

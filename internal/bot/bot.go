package bot

import (
	"context"
	"database/sql"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
	api *tgbotapi.BotAPI
	db  *sql.DB
}

func New(token string, db *sql.DB) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}

	return &Bot{
		api: api,
		db:  db,
	}, nil
}

func (b *Bot) Start(ctx context.Context) error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	for {
		select {
		case <-ctx.Done():
			return nil

		case update := <-updates:
			if update.Message == nil {
				continue
			}

			if update.Message.IsCommand() {
				switch update.Message.Command() {
				case "start":
					if err := b.handleStart(update.Message); err != nil {
						return err
					}
				}
			}
		}
	}
}

func (b *Bot) handleStart(msg *tgbotapi.Message) error {
	_, err := b.db.Exec(
		`INSERT INTO users (telegram_id, telegram_chat_id)
		 VALUES ($1, $2)
		 ON CONFLICT DO NOTHING`,
		msg.From.ID,
		msg.Chat.ID,
	)
	if err != nil {
		return err
	}

	reply := tgbotapi.NewMessage(
		msg.Chat.ID,
		"Привет! Твоя регистрация прошла успешно.",
	)

	_, err = b.api.Send(reply)
	return err
}

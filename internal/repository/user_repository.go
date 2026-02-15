package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID             int64
	TelegramID     int64
	TelegramChatID int64
}

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(
	ctx context.Context,
	telegramID,
	telegramChatID int64,
) (*User, error) {

	query := `
	INSERT INTO users (telegram_id, telegram_chat_id)
	VALUES ($1, $2)
	ON CONFLICT (telegram_id) DO UPDATE
	SET telegram_chat_id = EXCLUDED.telegram_chat_id
	RETURNING id
	`

	var id int64

	err := r.pool.QueryRow(
		ctx,
		query,
		telegramID,
		telegramChatID,
	).Scan(&id)

	if err != nil {
		return nil, fmt.Errorf("create or update user: %w", err)
	}

	return &User{
		ID:             id,
		TelegramID:     telegramID,
		TelegramChatID: telegramChatID,
	}, nil
}

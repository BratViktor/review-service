-- +goose Up
CREATE TABLE IF NOT EXISTS users (
                                     id BIGSERIAL PRIMARY KEY,
                                     telegram_id INTEGER NOT NULL UNIQUE,
                                     telegram_chat_id INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_users_chat_id ON users (telegram_chat_id);

-- +goose Down
DROP TABLE IF EXISTS users;

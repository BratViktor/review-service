-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users (
                                     id BIGSERIAL PRIMARY KEY,
                                     telegram_id BIGINT NOT NULL UNIQUE,
                                     telegram_chat_id BIGINT NOT NULL
);

CREATE INDEX idx_users_chat_id ON users (telegram_chat_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS users;
-- +goose StatementEnd

package config

import (
	"fmt"
	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
	_ "github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
)

type Config struct {
	DBHOST     string `env:"DB_HOST,required" `
	DBPORT     string `env:"DB_PORT,required" `
	DBUSER     string `env:"DB_USER,required" `
	DBPASSWORD string `env:"DB_PASSWORD" `
	DBNAME     string `env:"DB_NAME,required" `
	DBSSLMODE  string `env:"DB_SSLMODE"`
	BotToken   string `env:"BOT_TOKEN,required" `
	LogLevel   string `env:"LOG_LEVEL" default:"info"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Warn().Err(err).Msg(".env file not found, using system environment")
	}
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("failed to parse env: %w", err)
	}
	return &cfg, nil
}

package config

import (
	"github.com/caarlos0/env/v11"
	_ "github.com/joho/godotenv"
)

type Config struct {
	DBHOST     string `env:"DB_HOST,required" `
	DBPORT     string `env:"DB_PORT,required" `
	DBUSER     string `env:"DB_USER,required" `
	DBPASSWORD string `env:"DB_PASSWORD" `
	DBNAME     string `env:"DB_NAME,required" `
	DBSSLMODE  string `env:"DB_SSLMODE"`
	BotToken   string `env:"BOT_TOKEN,required" `
}

func Load() (*Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

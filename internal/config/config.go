package config

import (
	"github.com/caarlos0/env/v11"
	"time"
)

type Config struct {
	BOTToken   string        `env:"BOT_TOKEN,required"`
	DBHost     string        `env:"DB_HOST,required"`
	DBPort     string        `env:"DB_PORT" envDefault:"5432"`
	DBUser     string        `env:"DB_USER,required"`
	DBPassword string        `env:"DB_PASSWORD,required"`
	DBName     string        `env:"DB_NAME,required"`
	DBSSLMode  string        `env:"DB_SSL_MODE" envDefault:"disable"`
	DBMaxConn  int32         `env:"DB_MAX_CONNECT" envDefault:"10"`
	DBTimeout  time.Duration `env:"DB_TIMEOUT" envDefault:"5s"`
}

func Load() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

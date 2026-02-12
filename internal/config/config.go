package config

import (
	"os"
)

type Config struct {
	DBHOST     string
	DBPORT     string
	DBUSER     string
	DBPASSWORD string
	DBNAME     string
	DBSSLMode  string
	BotToken   string
}

func Load() Config {
	return Config{
		DBHOST:     os.Getenv("DBHOST"),
		DBPORT:     os.Getenv("DBPORT"),
		DBUSER:     os.Getenv("DBUSER"),
		DBPASSWORD: os.Getenv("DBPASSWORD"),
		DBNAME:     os.Getenv("DBNAME"),
		DBSSLMode:  os.Getenv("DB_SSL_MODE"),
		BotToken:   os.Getenv("BOT_TOKEN"),
	}
}

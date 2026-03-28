package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBDsn          string
	AnthropicAPIKey string
	Port           string
}

func Load() *Config {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return &Config{
		DBDsn:           os.Getenv("DB_DSN"),
		AnthropicAPIKey: os.Getenv("ANTHROPIC_API_KEY"),
		Port:            port,
	}
}

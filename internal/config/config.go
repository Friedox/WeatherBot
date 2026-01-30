package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	TelegramToken  string
	OpenWeatherKey string
	CacheTTL       time.Duration
}

func Load() *Config {
	godotenv.Load()

	ttl, _ := strconv.Atoi(getEnv("CACHE_TTL_MINUTES", "10"))

	return &Config{
		TelegramToken:  os.Getenv("TELEGRAM_BOT_TOKEN"),
		OpenWeatherKey: os.Getenv("OPENWEATHER_API_KEY"),
		CacheTTL:       time.Duration(ttl) * time.Minute,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}


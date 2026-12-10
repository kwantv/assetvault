package config

import (
	"fmt"
	"os"
	"strconv"

	_ "github.com/joho/godotenv/autoload"
)

type Config struct {
	Port             string
	DatabaseURL      string
	CookieSecure     bool
	FrontendOrigin   string
	AssetStoragePath string
}

func Load() (Config, error) {
	cookieSecure, err := strconv.ParseBool((env("COOKIE_SECURE", "false")))
	if err != nil {
		return Config{}, fmt.Errorf("invalid COOKIE_SECURE: %w", err)
	}

	databaseURL := env("DATABASE_URL", "")
	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	cfg := Config{
		Port:             env("PORT", "8080"),
		DatabaseURL:      databaseURL,
		CookieSecure:     cookieSecure,
		FrontendOrigin:   env("FRONTEND_ORIGIN", "http://localhost:3000"),
		AssetStoragePath: env("ASSET_STORAGE_PATH", "./data/assets"),
	}

	return cfg, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

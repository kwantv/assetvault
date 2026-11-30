package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port           string
	DatabaseURL    string
	CookieSecure   bool
	FrontendOrigin string
}

func Load() (Config, error) {
	cookieSecure, err := strconv.ParseBool((getEnv("COOKIE_SECURE", "false")))
	if err != nil {
		return Config{}, fmt.Errorf("invalid COOKIE_SECURE: %w", err)
	}

	databaseURL := getEnv("DATABASE_URL", "")
	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	cfg := Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    databaseURL,
		CookieSecure:   cookieSecure,
		FrontendOrigin: getEnv("FRONTEND_ORIGIN", "http://localhost:3000"),
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

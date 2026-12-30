package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	HTTPAddr string
	DatabaseURL string
	APIKeyPepper string
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr: envOr("HTTP_ADDR", ":8080"),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
		APIKeyPepper: os.Getenv("API_KEY_PEPPER"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if len(cfg.APIKeyPepper) < 32 {
		return Config{}, fmt.Errorf("API_KEY_PEPPER must contain at least 32 characters")
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

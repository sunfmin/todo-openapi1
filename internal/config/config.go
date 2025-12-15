package config

import (
	"os"
)

// Config holds application configuration
type Config struct {
	DatabaseURL      string
	Port             string
	HideErrorDetails bool
}

// Load loads configuration from environment variables
func Load() *Config {
	cfg := &Config{
		DatabaseURL:      getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/todo?sslmode=disable"),
		Port:             getEnv("PORT", "8080"),
		HideErrorDetails: getEnv("HIDE_ERROR_DETAILS", "") == "true",
	}
	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

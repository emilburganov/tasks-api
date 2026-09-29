package config

import (
	"fmt"
	"os"
	"strings"

	"tasks-api/internal/database"
)

type Config struct {
	ServerPort string
	DB         database.Config
}

func Load() (Config, error) {
	var missing []string

	require := func(key string) string {
		v := os.Getenv(key)

		if v == "" {
			missing = append(missing, key)
		}

		return v
	}

	cfg := Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),
		DB: database.Config{
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     getEnv("POSTGRES_PORT", "5432"),
			User:     require("POSTGRES_USER"),
			Password: require("POSTGRES_PASSWORD"),
			Name:     require("POSTGRES_DB"),
			SSLMode:  getEnv("POSTGRES_SSLMODE", "disable"),
		},
	}

	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required env vars: %s",
			strings.Join(missing, ", "))
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}

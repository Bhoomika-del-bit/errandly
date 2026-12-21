// Package config reads settings from environment variables.
package config

import "os"

type Config struct {
	Port        string
	DatabaseURL string
	FrontendURL string // allowed CORS origin
}

func Load() Config {
	return Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: getenv("DATABASE_URL", "postgres://errandly:errandly@localhost:5432/errandly?sslmode=disable"),
		FrontendURL: getenv("FRONTEND_URL", "http://localhost:3000"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Package config reads settings from environment variables, and from a .env
// file next to the API for secrets such as API keys (that file is git-ignored).
package config

import (
	"bufio"
	"os"
	"strings"
)

type Config struct {
	Port        string
	DatabaseURL string
	FrontendURL string // allowed CORS origin, and the base for links the bot sends

	GeminiAPIKey         string
	GeminiModel          string
	GeminiFallbackModels []string // used when GeminiModel is overloaded
	TelegramToken        string
}

func Load() Config {
	loadDotEnv(".env")
	return Config{
		Port:                 getenv("PORT", "8080"),
		DatabaseURL:          getenv("DATABASE_URL", "postgres://errandly:errandly@localhost:5432/errandly?sslmode=disable"),
		FrontendURL:          getenv("FRONTEND_URL", "http://localhost:3000"),
		GeminiAPIKey:         os.Getenv("GEMINI_API_KEY"),
		GeminiModel:          getenv("GEMINI_MODEL", "gemini-3.8-flash"),
		GeminiFallbackModels: splitList(getenv("GEMINI_FALLBACK_MODELS", "gemini-3.5-flash-lite")),
		TelegramToken:        os.Getenv("TELEGRAM_BOT_TOKEN"),
	}
}

// splitList turns "a, b" into ["a", "b"], dropping empties.
func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv reads KEY=VALUE lines. Variables already set in the environment win.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return // no .env file is fine
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if _, set := os.LookupEnv(key); !set {
			_ = os.Setenv(key, val)
		}
	}
}

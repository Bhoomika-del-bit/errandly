// Command api starts the Errandly HTTP server.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bhoomikarai/errandly/backend/internal/assistant"
	"github.com/bhoomikarai/errandly/backend/internal/bot"
	"github.com/bhoomikarai/errandly/backend/internal/categories"
	"github.com/bhoomikarai/errandly/backend/internal/config"
	"github.com/bhoomikarai/errandly/backend/internal/db"
	"github.com/bhoomikarai/errandly/backend/internal/httpx"
	"github.com/bhoomikarai/errandly/backend/internal/tasks"
	"github.com/bhoomikarai/errandly/backend/internal/users"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("connect database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		slog.Error("migrate", "err", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		pingCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(pingCtx); err != nil {
			httpx.Error(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	catStore := categories.NewStore(pool)
	taskStore := tasks.NewStore(pool)
	categories.Register(mux, catStore)
	users.Register(mux, pool)
	tasks.NewHandler(taskStore, catStore).Register(mux)

	// The AI assistant and Telegram bot switch on only when their keys are in backend/.env.
	var ai *assistant.Assistant
	if cfg.GeminiAPIKey != "" {
		ai = assistant.New(assistant.NewGemini(cfg.GeminiAPIKey, cfg.GeminiModel, cfg.GeminiFallbackModels...), catStore)
		slog.Info("AI assistant on", "model", cfg.GeminiModel, "fallbacks", strings.Join(cfg.GeminiFallbackModels, ","))
	} else {
		slog.Info("AI assistant off: add GEMINI_API_KEY to backend/.env to turn it on")
	}
	assistant.Register(mux, ai)

	if cfg.TelegramToken != "" && ai != nil {
		convos := bot.NewPGStore(pool)
		b := &bot.Bot{Msg: bot.NewClient(cfg.TelegramToken), AI: ai, Convos: convos, Customers: convos,
			Tasks: taskStore, Cats: catStore, WebURL: cfg.FrontendURL}
		go b.Run(ctx, bot.NewClient(cfg.TelegramToken))
	} else if cfg.TelegramToken != "" {
		slog.Info("Telegram bot off: it needs GEMINI_API_KEY too")
	}

	handler := httpx.Recoverer(httpx.Logger(httpx.CORS(cfg.FrontendURL, mux)))
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      150 * time.Second, // AI replies can take a while, with retries
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		slog.Info("api listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx) // finish in-flight requests before exiting
}

package main

import (
	"DevBook/internal/config"
	"DevBook/internal/router"
	"DevBook/internal/user"
	"log/slog"
	"net/http"
	"os"
	"time"
)

func main() {
	cfg, err := config.Load()

	if err != nil {
		newLogger("dev").Error("erro ao carregar configurações", "error", err)
		os.Exit(1)
	}

	logger := newLogger(cfg.Env)
	slog.SetDefault(logger)

	// Composition root: inicializa handlers e monta o roteador
	userHandler := user.NewHandler()
	handler := router.New(userHandler)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	logger.Info("servidor iniciado", "env", cfg.Env, "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		logger.Error("erro ao rodar o servidor", "error", err)
		os.Exit(1)
	}
}

// newLogger cria um logger baseado no ambiente de execução.
func newLogger(env string) *slog.Logger {
	if env == "prod" || env == "production" {
		return slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}

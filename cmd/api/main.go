package main

import (
	"DevBook/internal/config"
	"DevBook/internal/platform/postgres"
	"DevBook/internal/router"
	"DevBook/internal/user"
	"context"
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
	db, err := postgres.NewDB(context.Background(), cfg.DatabaseURL)
	if err != nil {
		logger.Error("erro ao conectar ao banco de dados", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	userRespository := postgres.NewUserRepository(db)
	userService := user.NewService(userRespository)
	userHandler := user.NewHandler(userService)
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

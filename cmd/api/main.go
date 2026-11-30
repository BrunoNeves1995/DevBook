package main

import (
	"DevBook/internal/router"
	"DevBook/internal/user"
	"log/slog"
	"net/http"
	"os"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Composition root: inicializa handlers e monta o roteador
	userHandler := user.NewHandler()
	handler := router.New(userHandler)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	logger.Info("servidor iniciado", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		logger.Error("erro ao rodar o servidor", "error", err)
		os.Exit(1)
	}
}

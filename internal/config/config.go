package config

import (
	"errors"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Env         string
	Port        string
	DatabaseURL string
}

func Load() (*Config, error) {
	//Carrega .env se existir
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, errors.New("DATABASE_URL não definida")
	}

	return &Config{
		Env:         strings.ToLower(getEnv("APP_ENV", "dev")),
		Port:        getEnv("API_PORT", "8080"),
		DatabaseURL: dbURL,
	}, nil
}

// getEnv retorna o valor da variável de ambiente especificada ou o valor de fallback se a variável não estiver definida.
func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
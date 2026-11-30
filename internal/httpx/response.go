package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// WriteJSON serializa payload como JSON e escreve o status HTTP na resposta.
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if payload == nil || status == http.StatusNoContent {
		return
	}

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("erro ao serializar resposta JSON", "error", err)
	}
}

// WriteError escreve uma resposta de erro padronizada em JSON.
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, map[string]string{
		"error": message,
	})
}

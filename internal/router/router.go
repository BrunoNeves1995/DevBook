package router

import (
	"DevBook/internal/user"
	"net/http"
)

// New configura o roteador HTTP nativo e registra os endpoints da API.
func New(userHandler *user.Handler) http.Handler {
	mux := http.NewServeMux()

	// Rota de saúde da API
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})

	// Rotas de usuários
	usuarios(mux, userHandler)

	return mux
}

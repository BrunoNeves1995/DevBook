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
	mux.HandleFunc("POST /usuarios", userHandler.Create)
	mux.HandleFunc("GET /usuarios", userHandler.GetAll)
	mux.HandleFunc("GET /usuarios/{id}", userHandler.GetByID)
	mux.HandleFunc("PUT /usuarios/{id}", userHandler.Update)
	mux.HandleFunc("DELETE /usuarios/{id}", userHandler.Delete)

	return mux
}

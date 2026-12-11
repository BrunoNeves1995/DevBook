package router

import (
	"DevBook/internal/user"
	"net/http"
)

func usuarios(mux *http.ServeMux, userHandler *user.Handler) {
	mux.HandleFunc("POST /usuarios", userHandler.Create)
	mux.HandleFunc("GET /usuarios", userHandler.GetAll)
	mux.HandleFunc("GET /usuarios/{id}", userHandler.GetByID)
	mux.HandleFunc("PUT /usuarios/{id}", userHandler.Update)
	mux.HandleFunc("DELETE /usuarios/{id}", userHandler.Delete)
}

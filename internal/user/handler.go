package user

import (
	"DevBook/internal/httpx"
	"net/http"
)

// Handler agrupa os endpoints HTTP relacionados a usuários.
type Handler struct {
	// Futuramente: service *Service
}

// NewHandler cria uma instância de Handler com suas dependências.
func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusCreated, map[string]string{
		"message": "Usuário criado com sucesso!",
	})
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, []string{
		"usuario1", "usuario2",
	})
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	httpx.WriteJSON(w, http.StatusOK, map[string]string{
		"id":   id,
		"name": "usuario1",
	})
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	httpx.WriteJSON(w, http.StatusOK, map[string]string{
		"id":      id,
		"message": "Usuário atualizado com sucesso!",
	})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	httpx.WriteJSON(w, http.StatusOK, map[string]string{
		"id":      id,
		"message": "Usuário deletado com sucesso!",
	})
}

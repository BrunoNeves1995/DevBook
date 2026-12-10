package user

import (
	"DevBook/internal/httpx"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
)

// Handler agrupa os endpoints HTTP relacionados a usuários.
type Handler struct {
	service *Service
}

// NewHandler cria uma instância de Handler com suas dependências.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	// 1. Limita o tamanho do corpo da requisição (1 MB)
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB

	// 2. Decodifica o JSON recebido para o DTO de entrada
	var createInput CreateInput
	createInputJson := json.NewDecoder(r.Body)
	createInputJson.DisallowUnknownFields() // valida dados recebido com da struc

	if err := createInputJson.Decode(&createInput); err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Erro ao decodificar JSON: " + err.Error(),
		})
		return
	}

	// 4. Aqui você chamaria o serviço para criar o usuário no banco de dados.
	createdUser, err := h.service.Create(r.Context(), createInput)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			// 400: o cliente mandou um JSON válido, mas a regra de negócio recusou.
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrAlreadyExists):
			// 409: o cliente mandou um JSON válido, mas a regra de negócio recusou.
			httpx.WriteError(w, http.StatusConflict, err.Error())
		default:
			slog.Error("erro ao criar usuário", "error", err)
			httpx.WriteError(w, http.StatusInternalServerError, "erro interno ao criar usuário")
		}
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, createdUser)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	nomeOuNick := r.URL.Query().Get("filtro")

	users, err := h.service.GetAll(r.Context(), nomeOuNick)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			slog.Error("erro ao buscar usuários", "error", err)
			httpx.WriteError(w, http.StatusInternalServerError, "erro interno ao buscar usuários")
		}
		return
	}
	httpx.WriteJSON(w, http.StatusOK, users)

}
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := getByIdParam(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrNotFound):
			// 404: o id é um número válido e esse usuário não existe.
			httpx.WriteError(w, http.StatusNotFound, err.Error())
		default:
			slog.Error("erro ao buscar usuário", "error", err)
			httpx.WriteError(w, http.StatusInternalServerError, "erro interno ao buscar usuário")
		}
		return
	}
	httpx.WriteJSON(w, http.StatusOK, user)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	// 1. Limita o tamanho do corpo da requisição (1 MB)
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB

	id, err := getByIdParam(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var updateInput UpdateInput
	updateInputJson := json.NewDecoder(r.Body)
	updateInputJson.DisallowUnknownFields() // valida dados recebido com da struct

	if err := updateInputJson.Decode(&updateInput); err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Erro ao decodificar JSON: " + err.Error(),
		})
		return
	}

	userUpdated, err := h.service.Update(r.Context(), id, updateInput)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrNotFound):
			httpx.WriteError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrTransactionConflict):
			httpx.WriteError(w, http.StatusConflict, err.Error())
		case errors.Is(err, ErrPermissionUpdate):
			httpx.WriteError(w, http.StatusForbidden, err.Error())
		case errors.Is(err, ErrAlreadyExists):
			httpx.WriteError(w, http.StatusConflict, err.Error())
		default:
			slog.Error("erro ao atualizar usuário", "error", err)
			httpx.WriteError(w, http.StatusInternalServerError, "erro interno ao atualizar usuário")
		}
		return
	}

	httpx.WriteJSON(w, http.StatusOK, userUpdated)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := getByIdParam(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrNotFound):
			httpx.WriteError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrTransactionConflict):
			httpx.WriteError(w, http.StatusConflict, err.Error())
		case errors.Is(err, ErrPermissionUpdate):
			httpx.WriteError(w, http.StatusForbidden, err.Error())
		default:
			slog.Error("erro ao deletar usuário", "error", err)
			httpx.WriteError(w, http.StatusInternalServerError, "erro interno ao deletar usuário")
		}
		return
	}
	httpx.WriteJSON(w, http.StatusNoContent, nil)
}

func getByIdParam(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("id inválido: %w", err)
	}
	return id, nil
}

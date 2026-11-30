package router_test

import (
	"DevBook/internal/router"
	"DevBook/internal/user"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	h := router.New(user.NewHandler())

	tests := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "ping",
			method:     http.MethodGet,
			target:     "/ping",
			wantStatus: http.StatusOK,
			wantBody:   "pong",
		},
		{
			name:       "create user",
			method:     http.MethodPost,
			target:     "/usuarios",
			wantStatus: http.StatusCreated,
			wantBody:   "Usuário criado com sucesso!",
		},
		{
			name:       "get all users",
			method:     http.MethodGet,
			target:     "/usuarios",
			wantStatus: http.StatusOK,
			wantBody:   "usuario1",
		},
		{
			name:       "get user by id",
			method:     http.MethodGet,
			target:     "/usuarios/42",
			wantStatus: http.StatusOK,
			wantBody:   `"id":"42"`,
		},
		{
			name:       "update user",
			method:     http.MethodPut,
			target:     "/usuarios/42",
			wantStatus: http.StatusOK,
			wantBody:   "Usuário atualizado com sucesso!",
		},
		{
			name:       "delete user",
			method:     http.MethodDelete,
			target:     "/usuarios/42",
			wantStatus: http.StatusOK,
			wantBody:   "Usuário deletado com sucesso!",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.target, nil)
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Fatalf("body = %q, want substring %q", rec.Body.String(), tc.wantBody)
			}
		})
	}
}

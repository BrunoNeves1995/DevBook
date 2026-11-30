package user

import (
	"errors"
	"strings"
	"time"
)

// User representa o usuário persistido no sistema.
type User struct {
	ID        uint64    `json:"id,omitempty"`
	Nome      string    `json:"nome,omitempty"`
	Nick      string    `json:"nick,omitempty"`
	Email     string    `json:"email,omitempty"`
	Senha     string    `json:"senha,omitempty"`
	CriadoEm  time.Time `json:"criado_em,omitempty"`
}

// CreateInput representa os dados esperados no POST /usuarios.
type CreateInput struct {
	Nome  string `json:"nome"`
	Nick  string `json:"nick"`
	Email string `json:"email"`
	Senha string `json:"senha"`
}

//Valida os dados de entrada para criacao do usuaio
func (in *CreateInput) Validate() error {
	if strings.TrimSpace(in.Nome) == "" {
		return errors.New("nome é obrigatório")
	}
	if strings.TrimSpace(in.Nick) == "" {
		return errors.New("nick é obrigatório")
	}
	if strings.TrimSpace(in.Email) == "" {
		return errors.New("email é obrigatório")
	}
	if len(in.Senha) < 6 {
		return errors.New("senha deve ter pelo menos 6 caracteres")
	}
	return nil
}
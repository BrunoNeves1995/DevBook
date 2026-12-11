package user

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// User representa o usuário persistido no sistema.
type User struct {
	ID       uint64    `json:"id,omitzero"`
	Nome     string    `json:"nome,omitempty"`
	Nick     string    `json:"nick,omitempty"`
	Email    string    `json:"email,omitempty"`
	Senha    string    `json:"-"`
	CriadoEm time.Time `json:"criado_em,omitzero"`
}

// CreateInput representa os dados esperados no POST /usuarios.
type CreateInput struct {
	Nome  string `json:"nome"`
	Nick  string `json:"nick"`
	Email string `json:"email"`
	Senha string `json:"senha"`
}

// Valida os dados de entrada para criacao do usuaio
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
	if !validEmail(in.Email) {
		return errors.New("email inválido")
	}

	if len(in.Senha) < 6 {
		return errors.New("senha deve ter pelo menos 6 caracteres")
	}
	return nil
}

// UpdateInput representa os dados esperados no PUT /usuarios/{id}.
type UpdateInput struct {
	Nome  string `json:"nome"`
	Senha string `json:"senha,omitempty"`
}

// Valida os dados de entrada para atualização do usuário
func (in *UpdateInput) UpdateValidate(user *User) (*User, error) {
	in.Nome = strings.TrimSpace(in.Nome)
	in.Senha = strings.TrimSpace(in.Senha)

	if in.Nome == "" && in.Senha == "" {
		return nil, fmt.Errorf("%w: dados de atualização não podem ser nulos", ErrInvalidInput)
	}

	if in.Senha != "" && len(in.Senha) < 6 {
		return nil, fmt.Errorf("%w: senha deve ter pelo menos 6 caracteres", ErrInvalidInput)
	}

	if in.Nome != "" {
		user.Nome = in.Nome
	}

	if in.Senha != "" {
		hash, err := newHash(in)
		if err != nil {
			return nil, err
		}
		user.Senha = string(hash)
	}
	return user, nil
}

type passwordInput interface {
	password() string
}

func (in CreateInput) password() string {
	return strings.TrimSpace(in.Senha)
}

func (in UpdateInput) password() string {
	return strings.TrimSpace(in.Senha)
}

func newHash(input passwordInput) ([]byte, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(input.password()), bcrypt.DefaultCost)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return nil, fmt.Errorf("%w: senha muito longa", ErrInvalidInput)
		}
		return nil, fmt.Errorf("erro ao gerar hash da senha: %w", err)
	}
	return hash, nil
}

func VerifyPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func validEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}
	domain := addr.Address[strings.LastIndex(addr.Address, "@")+1:]
	return addr.Address == email && strings.Contains(domain, ".")
}

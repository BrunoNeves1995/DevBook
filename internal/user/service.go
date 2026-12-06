package user

import (
	"context"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidInput = errors.New("dados inválidos")

// Service centraliza as regras de negócio de usuários.
type Service struct {
	repo Repository
}

// NewService cria um Service injetando a interface Repository.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Create cria um novo usuário.
func (s *Service) Create(ctx context.Context, input CreateInput) (*User, error) {
	// 1. Normaliza os dados antes de validar e salvar
	input.Nome = strings.TrimSpace(input.Nome)
	input.Nick = strings.TrimSpace(input.Nick)
	input.Email = strings.TrimSpace(input.Email)

	// 2.Valida os dados de entrada
	if err := input.Validate(); err != nil {
		return nil, ErrInvalidInput
	}

	// 3. Gera o hash seguro da senha (nunca salva senha em texto puro)
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Senha), bcrypt.DefaultCost)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return nil, errors.New("senha muito longa: " + ErrInvalidInput.Error())
		}
		return nil, errors.New("erro ao gerar hash da senha: " + err.Error())
	}

	// 4. Monta a entidade User e persiste via interface Repository
	u := &User{
		Nome:  input.Nome,
		Nick:  input.Nick,
		Email: input.Email,
		Senha: string(hash),
	}

	if err := s.repo.Create(ctx, u); err != nil {
		return nil, errors.New("erro ao criar usuário: " + err.Error())
	}

	return u, nil
}

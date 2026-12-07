package user

import (
	"context"
	"errors"
	"fmt"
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
		return nil, fmt.Errorf("%w: %s", ErrInvalidInput, err)
	}

	// 3. Gera o hash seguro da senha (nunca salva senha em texto puro)
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Senha), bcrypt.DefaultCost)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return nil, fmt.Errorf("%w: senha muito longa", ErrInvalidInput)
		}
		return nil, fmt.Errorf("erro ao gerar hash da senha: %w", err)
	}

	// 4. Monta a entidade User e persiste via interface Repository
	u := &User{
		Nome:  input.Nome,
		Nick:  input.Nick,
		Email: input.Email,
		Senha: string(hash),
	}

	if err := s.repo.Create(ctx, u); err != nil {
		if errors.Is(err, ErrAlreadyExists) {
			return nil, err
		}
		return nil, fmt.Errorf("erro ao criar usuário: %w", err)
	}

	return u, nil
}

func (s *Service) GetAll(ctx context.Context, nomeOuNick string) ([]User, error) {
	nomeOuNick = strings.TrimSpace(nomeOuNick)
	if nomeOuNick == "" {
		return nil, fmt.Errorf("%w: nenhum parametro de busca fornecido", ErrInvalidInput)
	}

	users, err := s.repo.GetAll(ctx, nomeOuNick)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar usuários: %w", err)
	}
	return users, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*User, error) {
	if id < 1 {
		return nil, fmt.Errorf("%w: id inválido", ErrInvalidInput)
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("erro ao buscar usuário: %w", err)
	}
	return user, nil
}

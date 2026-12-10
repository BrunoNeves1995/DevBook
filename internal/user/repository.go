package user

import (
	"context"
	"errors"
)

var (
	ErrNotFound            = errors.New("usuário não encontrado")
	ErrAlreadyExists       = errors.New("nick ou e-mail já cadastrado")
	ErrPermissionUpdate    = errors.New("usuario nao tem permissao para atualizar")
	ErrTransactionConflict = errors.New("duas transacoes tentaram deletar o mesmo usuario")
)

// Repository define o contrato de persistência para usuários.
type Repository interface {
	Create(ctx context.Context, user *User) error
	GetAll(ctx context.Context, nomeOuNick string) ([]User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id int64) error
	/*
		GetByNickOrEmail(ctx context.Context, nickOrEmail string) (*User, error)
	*/
}

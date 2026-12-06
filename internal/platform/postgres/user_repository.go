package postgres

import (
	"DevBook/internal/user"
	userpkg "DevBook/internal/user"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

// Garante em tempo de compilação que UserRepository implementa user.Repository.
var _ user.Repository = (*UserRepository)(nil)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create implements [user.Repository].
func (ur *UserRepository) Create(ctx context.Context, user *user.User) error {
	const query = `
		INSERT INTO usuarios (nome, nick, email, senha) 
		VALUES ($1, $2, $3, $4)
		RETURNING id, criado_em
	`
	err := ur.db.QueryRowContext(ctx, query, user.Nome, user.Nick, user.Email, user.Senha).Scan(&user.ID, &user.CriadoEm)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return userpkg.ErrAlreadyExists
		}
		return fmt.Errorf("error ao criar usuario no banco: %w", err)
	}
	return nil
}

package postgres

import (
	"DevBook/internal/user"
	userpkg "DevBook/internal/user"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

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

func (ur *UserRepository) GetAll(ctx context.Context, nomeOuNick string) ([]user.User, error) {
	const query = `
		SELECT id, nome, nick, email, criado_em
		FROM usuarios
		WHERE nome ILIKE $1 ESCAPE '\' OR nick ILIKE $2 ESCAPE '\'
		ORDER BY id
	`
	pattern := "%"
	if nomeOuNick != "" {
		pattern = "%" + escapeLike(nomeOuNick) + "%"
	}

	rows, err := ur.db.QueryContext(ctx, query, pattern, pattern)
	if err != nil {
		return nil, fmt.Errorf("error ao buscar usuarios no banco: %w", err)
	}
	defer rows.Close()

	// Slice vazio (não nil) para o JSON sair como [] quando não houver linhas
	users := make([]user.User, 0)
	for rows.Next() {
		var u user.User
		if err := rows.Scan(&u.ID, &u.Nome, &u.Nick, &u.Email, &u.CriadoEm); err != nil {
			return nil, fmt.Errorf("error ao escanear usuario: %w", err)
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error ao iterar sobre usuarios: %w", err)
	}

	return users, nil
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

func (ur *UserRepository) GetByID(ctx context.Context, id int64) (*user.User, error) {
	const query = `
		SELECT id, nome, nick, email, criado_em
		FROM usuarios
		WHERE id = $1
	`
	var u user.User
	err := ur.db.QueryRowContext(ctx, query, id).Scan(&u.ID, &u.Nome, &u.Nick, &u.Email, &u.CriadoEm)
	if err != nil {
		// sql.ErrNoRows é detalhe do driver. O domínio só conhece ErrNotFound.
		if errors.Is(err, sql.ErrNoRows) {
			return nil, user.ErrNotFound
		}
		return nil, fmt.Errorf("error ao buscar usuario no banco: %w", err)
	}
	return &u, nil
}

func (ur *UserRepository) Update(ctx context.Context, user *user.User) error {
	const query = `
		UPDATE usuarios
		SET nome = $1, 
			senha = COALESCE(NULLIF($2, ''), senha)
		WHERE id = $3
		RETURNING id
	`
	err := ur.db.QueryRowContext(ctx, query, user.Nome, user.Senha, user.ID).Scan(&user.ID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return userpkg.ErrAlreadyExists
		}
		return fmt.Errorf("error ao atualizar usuario no banco: %w", err)
	}
	return nil
}

func (ur *UserRepository) Delete(ctx context.Context, id int64) error {
	const query = `
		DELETE FROM usuarios
		WHERE id = $1
	`
	result, err := ur.db.ExecContext(ctx, query, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return userpkg.ErrNotFound
		}
		if errors.As(err, &pgErr) && pgErr.Code == "40P01" {
			return userpkg.ErrTransactionConflict
		}
		if errors.As(err, &pgErr) && pgErr.Code == "42501" {
			return userpkg.ErrPermissionUpdate
		}

		return fmt.Errorf("error ao deletar usuario no banco: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar quantas linhas foram afetadas ao deletar usuario: %w", err)
	}

	if rowsAffected == 0 {
		return userpkg.ErrNotFound
	}
	return nil
}

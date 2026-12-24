package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/dorsone/gogram/internal/db"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	uniqueViolation = "23505"
)

type Repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) *Repository {
	return &Repository{q: q}
}

func (r *Repository) Create(ctx context.Context, email string, name string, passwordHash string) (User, error) {
	row, err := r.q.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		Name:         pgtype.Text{String: name, Valid: true},
		PasswordHash: passwordHash,
	})

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return User{}, ErrEmailTaken
		}

		return User{}, fmt.Errorf("insert user: %w", err)
	}

	return User{ID: row.ID, Email: row.Email, Name: row.Name.String, CreatedAt: row.CreatedAt}, nil
}

func (r *Repository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	exists, err := r.q.UserExistsByEmail(ctx, email)
	if err != nil {
		return false, fmt.Errorf("check user email: %w", err)
	}

	return exists, nil
}

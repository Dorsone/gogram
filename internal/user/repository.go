package user

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dorsone/gogram/internal/db"
	"github.com/jackc/pgx/v5"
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

func (r *Repository) Create(ctx context.Context, email string, name string, username string, passwordHash string) (User, error) {
	row, err := r.q.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		Username:     pgtype.Text{String: username, Valid: true},
		Name:         pgtype.Text{String: name, Valid: true},
		PasswordHash: passwordHash,
	})

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			if strings.Contains(pgErr.ConstraintName, "username") {
				return User{}, ErrUsernameTaken
			}
			return User{}, ErrEmailTaken
		}

		return User{}, fmt.Errorf("insert user: %w", err)
	}

	return User{ID: row.ID, Email: row.Email, Username: row.Username.String, Name: row.Name.String, CreatedAt: row.CreatedAt}, nil
}

func (r *Repository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	return r.q.UserExistsByEmail(ctx, email)
}
func (r *Repository) Search(ctx context.Context, query string) ([]SearchItem, error) {
	rows, err := r.q.SearchUsers(ctx, pgtype.Text{String: query, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("search users: %w", err)
	}

	items := make([]SearchItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, SearchItem{
			ID:   row.ID,
			Name: row.Name.String,
		})
	}
	return items, nil
}

func (r *Repository) GetByUsername(ctx context.Context, username string) (Profile, error) {
	row, err := r.q.GetUserByUsername(ctx, pgtype.Text{String: username, Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Profile{}, ErrUserNotFound
		}
		return Profile{}, fmt.Errorf("get user by username: %w", err)
	}

	return Profile{ ID: row.ID, Name: row.Name.String, Username: row.Username.String, Bio: row.Bio.String,}, nil
}

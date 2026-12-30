package chat

import (
	"context"
	"errors"
	"fmt"

	"github.com/dorsone/gogram/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) *Repository {
	return &Repository{q: q}
}

func (r *Repository) FindPrivate(ctx context.Context, key string) (int64, error) {
	id, err := r.q.GetPrivateChat(ctx, pgtype.Text{String: key, Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrChatNotFound
		}
		return 0, fmt.Errorf("find private chat: %w", err)
	}
	return id, nil
}

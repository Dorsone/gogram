package chat

import (
	"context"
	"fmt"

	"github.com/dorsone/gogram/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) *Repository {
	return &Repository{q: q}
}

func (r *Repository) Create(ctx context.Context, chatType string, title string) (Chat, error) {
	if chatType != "private" && chatType != "group" {
		return Chat{}, ErrInvalidChatType
	}

	if chatType == "group" && title == "" {
		return Chat{}, ErrInvalidTitle
	}

	row, err := r.q.CreateChat(ctx, db.CreateChatParams{
		Type: chatType,
		Title: pgtype.Text{
			String: title,
			Valid:  title != "",
		},
	})

	if err != nil {
		return Chat{}, fmt.Errorf("insert chat: %w", err)
	}

	return Chat{
		ID:        row.ID,
		Type:      row.Type,
		Title:     row.Title.String,
		CreatedAt: row.CreatedAt,
	}, nil
}
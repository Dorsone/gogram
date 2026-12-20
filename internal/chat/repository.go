package chat

import (
	"context"

	"github.com/dorsone/gogram/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) *Repository {
	return &Repository{q: q}
}

func (r *Repository) Create(ctx context.Context, chatType string, title *string, directKey *string) (Chat, error) {

	var chatTitle pgtype.Text
	if title != nil {
		chatTitle = pgtype.Text{
			String: *title,
			Valid:  true,
		}
	}

	var chatDirectKey pgtype.Text
	if directKey != nil {
		chatDirectKey = pgtype.Text{
			String: *directKey,
			Valid:  true,
		}
	}

	row, err := r.q.CreateChat(ctx, db.CreateChatParams{
		Type:      chatType,
		Title:     chatTitle,
		DirectKey: chatDirectKey,
	})

	if err != nil {
		return Chat{}, err
	}

	var resultTitle *string

	if row.Title.Valid {
		resultTitle = &row.Title.String
	}

	var resultDirectKey *string

	if row.DirectKey.Valid {
		resultDirectKey = &row.DirectKey.String
	}

	return Chat{
		ID:        row.ID,
		Type:      row.Type,
		Title:     resultTitle,
		DirectKey: resultDirectKey,
		CreatedAt: row.CreatedAt,
	}, nil
}

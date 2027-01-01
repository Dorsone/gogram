package chat

import (
	"context"
	"errors"
	"fmt"

	"github.com/dorsone/gogram/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	q    *db.Queries
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		q: db.New(pool), pool: pool,
	}
}

func (r *Repository) findPrivateChat(ctx context.Context, directKey string) (int64, bool, error) {
	chatID, err := r.q.FindPrivateChat(ctx, pgtype.Text{
		String: directKey,
		Valid:  true,
	})
	if err == nil {
		return chatID, true, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	return 0, false, err
}

func privateChatKey(userID, recipientID int64) string {
	return fmt.Sprintf("%d:%d", min(userID, recipientID), max(userID, recipientID))
}

func (r *Repository) openPrivate(ctx context.Context, userID, recipientID int64) (chatID int64, created bool, err error) {
	directKey := privateChatKey(userID, recipientID)
	chatID, found, err := r.findPrivateChat(ctx, directKey)

	if err != nil {
		return 0, false, err
	}
	if found {
		return chatID, false, nil
	}

	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		qtx := r.q.WithTx(tx)

		newChatID, err := qtx.CreatePrivateChat(ctx, pgtype.Text{String: directKey, Valid: true})
		if err != nil {
			return err
		}

		err = qtx.AddPrivateChatMembers(ctx, db.AddPrivateChatMembersParams{
			ChatID:   newChatID,
			UserID:   userID,
			UserID_2: recipientID})
		if err != nil {
			return err
		}
		chatID = newChatID
		return nil
	})

	if errors.Is(err, pgx.ErrNoRows) {
		chatID, found, err := r.findPrivateChat(ctx, directKey)
		if err != nil {
			return 0, false, err
		}
		if found {
			return chatID, false, nil
		}
		return 0, false, errors.New("chat not found after insert conflict")
	}

	if err != nil {
		return 0, false, err
	}
	return chatID, true, nil
}

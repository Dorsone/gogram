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
		q:    db.New(pool),
		pool: pool,
	}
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

func (r *Repository) CreatePrivate(ctx context.Context, key string, userID, otherUserID int64) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)
	qtx := r.q.WithTx(tx)
	id, err := qtx.CreatePrivateChat(ctx, pgtype.Text{String: key, Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrChatAlreadyCreated
		}
		return 0, fmt.Errorf("create private chat: %w", err)
	}
	err = qtx.AddChatMember(ctx, db.AddChatMemberParams{
		ChatID: id,
		UserID: userID,
	})
	if err != nil {
		return 0, fmt.Errorf("add members to chat: %w", err)
	}
	err = qtx.AddChatMember(ctx, db.AddChatMemberParams{
		ChatID: id,
		UserID: otherUserID,
	})
	if err != nil {
		return 0, fmt.Errorf("add members to chat: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return 0, fmt.Errorf("commit transaction: %w", err)
	}
	return id, nil
}

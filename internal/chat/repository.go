package chat

import (
	"context"
	"errors"
	"fmt"

	"github.com/dorsone/gogram/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
)

type Repository struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool: pool,
		q:    db.New(pool),
	}
}

func (r *Repository) FindPrivateByDirectKey(ctx context.Context, directKey string) (Chat, bool, error) {
	row, err := r.q.GetPrivateChatByDirectKey(ctx, pgtype.Text{String: directKey, Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Chat{}, false, nil
		}
		return Chat{}, false, fmt.Errorf("get private chat: %w", err)
	}

	return Chat{
		ID:        row.ID,
		Type:      row.Type,
		CreatedAt: row.CreatedAt,
	}, true, nil
}

func (r *Repository) CreatePrivateWithMembers(ctx context.Context, directKey string, userA, userB int64) (Chat, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Chat{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := r.q.WithTx(tx)

	row, err := qtx.CreatePrivateChat(ctx, pgtype.Text{String: directKey, Valid: true})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			_ = tx.Rollback(ctx)
			existing, ok, findErr := r.FindPrivateByDirectKey(ctx, directKey)
			if findErr != nil {
				return Chat{}, findErr
			}
			if ok {
				return existing, nil
			}
		}
		return Chat{}, fmt.Errorf("create private chat: %w", err)
	}

	for _, uid := range []int64{userA, userB} {
		if err := qtx.AddChatMember(ctx, db.AddChatMemberParams{
			ChatID: row.ID,
			UserID: uid,
		}); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
				return Chat{}, ErrUserNotFound
			}
			return Chat{}, fmt.Errorf("add chat member %d: %w", uid, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return Chat{}, fmt.Errorf("commit tx: %w", err)
	}

	return Chat{
		ID:        row.ID,
		Type:      row.Type,
		CreatedAt: row.CreatedAt,
	}, nil
}

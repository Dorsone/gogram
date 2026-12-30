package block

import (
	"context"
	"errors"
	"fmt"

	"github.com/dorsone/gogram/internal/db"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
	checkViolation      = "23514"
)

type Repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) *Repository {
	return &Repository{q: q}
}

func (r *Repository) Block(ctx context.Context, userID, blockedUserID int64) (Block, error) {
	row, err := r.q.BlockUser(ctx, db.BlockUserParams{
		UserID:        userID,
		BlockedUserID: blockedUserID,
	})

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case uniqueViolation:
				return Block{}, ErrAlreadyBlocked
			case foreignKeyViolation:
				return Block{}, ErrUserNotFound
			case checkViolation:
				return Block{}, ErrSelfBlock
			}
		}
		return Block{}, fmt.Errorf("insert block: %w", err)
	}
	return Block{
		ID:            row.ID,
		UserID:        row.UserID,
		BlockedUserID: row.BlockedUserID,
		CreatedAt:     row.CreatedAt,
	}, nil
}

func (r *Repository) Unblock(ctx context.Context, userID, blockedUserID int64) error {
	rows, err := r.q.UnblockUser(ctx, db.UnblockUserParams{
		UserID:        userID,
		BlockedUserID: blockedUserID,
	})
	if err != nil {
		return fmt.Errorf("delete block: %w", err)
	}
	if rows == 0 {
		return ErrNotBlocked
	}
	return nil
}

func (r *Repository) IsBlocked(ctx context.Context, userID, blockedUserID int64) (bool, error) {
	blocked, err := r.q.IsBlocked(ctx, db.IsBlockedParams{
		UserID:        userID,
		BlockedUserID: blockedUserID,
	})
	if err != nil {
		return false, fmt.Errorf("check block: %w", err)
	}
	return blocked, nil
}

func (r *Repository) List(ctx context.Context, userID int64) ([]BlockedUser, error) {
	rows, err := r.q.ListBlockedUsers(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list blocked users: %w", err)
	}
	users := make([]BlockedUser, 0, len(rows))
	for _, row := range rows {
		users = append(users, BlockedUser{
			ID:        row.ID,
			Name:      row.Name.String,
			BlockedAt: row.CreatedAt})
	}
	return users, nil
}

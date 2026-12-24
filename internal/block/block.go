package block

import (
	"errors"
	"time"
)

type Block struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	BlockedUserID int64     `json:"blocked_user_id"`
	CreatedAt     time.Time `json:"created_at"`
}

type BlockedUser struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	BlockedAt time.Time `json:"blocked_at"`
}

var (
	ErrAlreadyBlocked = errors.New("user already blocked")
	ErrSelfBlock      = errors.New("cannot block yourself")
	ErrUserNotFound   = errors.New("user not found")
	ErrNotBlocked     = errors.New("user not blocked")
)

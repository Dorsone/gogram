package chat

import (
	"errors"
	"time"
)

var (
	ErrInvalidUserID = errors.New("invalid user id")
	ErrSelfChat      = errors.New("cannot create private chat with yourself")
	ErrUserNotFound  = errors.New("target user not found")
)

type Chat struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

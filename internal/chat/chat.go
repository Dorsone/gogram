package chat
import (
	"errors"
	"time"
)

type Chat struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	ErrInvalidChatType = errors.New("invalid chat type")
	ErrInvalidTitle    = errors.New("invalid title")
)
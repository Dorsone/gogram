package chat

import "time"

type Chat struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	Title     *string   `json:"title"`
	DirectKey *string   `json:"direct_key"`
	CreatedAt time.Time `json:"created_at"`
}

-- name: CreateChat :one
INSERT INTO chats (type, title)
VALUES ($1, $2)
RETURNING id, type, title, created_at;
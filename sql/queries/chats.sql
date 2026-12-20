-- name: CreateChat :one
INSERT INTO chats(type, title, direct_key)
VALUES ($1, $2, $3)
RETURNING id, type, title, direct_key,created_at;

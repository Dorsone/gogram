-- name: CreateUser :one
INSERT INTO users(email, name, password_hash, email_verified_at)
VALUES ($1, $2, $3, now())
RETURNING id, email, name, created_at;

-- name: UserExistsByEmail :one
SELECT EXISTS (SELECT 1 FROM users WHERE email = $1);

-- name: SearchUsers :many
SELECT id, name, username
FROM users
WHERE username ILIKE sqlc.arg(search)::text || '%'
ORDER BY username
LIMIT 20;

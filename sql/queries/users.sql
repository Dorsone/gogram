-- name: CreateUser :one
INSERT INTO users(email, name, password_hash)
VALUES ($1, $2, $3)
RETURNING id, email, name, created_at;

-- name: UserExistsByEmail :one
SELECT EXISTS (SELECT 1 FROM users WHERE email = $1);

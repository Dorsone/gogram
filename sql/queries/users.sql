-- name: CreateUser :one
INSERT INTO users(email, username, name, password_hash, email_verified_at)
    VALUES ($1, $2, $3, $4, now())
    RETURNING id, email, username, name, created_at;

-- name: UserExistsByEmail :one
SELECT EXISTS (SELECT 1 FROM users WHERE email = $1);

-- name: UserExistsByUsername :one
SELECT EXISTS (SELECT 1 FROM users WHERE username = $1);

-- name: SearchUsers :many
SELECT id, name
    FROM users
    WHERE deleted_at IS NULL
    AND (username ILIKE '%' || $1 || '%' OR name ILIKE '%' || $1 || '%')
    LIMIT 20;

-- name: GetUserByUsername :one
SELECT id, name, username, bio
    FROM users
    WHERE username = $1
    AND deleted_at IS NULL;

-- name: BlockUser :one
INSERT INTO user_blocks(user_id, blocked_user_id)
VALUES($1, $2)
RETURNING id, user_id, blocked_user_id, created_at;

-- name: UnblockUser :execrows
DELETE FROM user_blocks WHERE user_id = $1 AND blocked_user_id = $2;

-- name: IsBlocked :one
SELECT EXISTS(
    SELECT 1 FROM user_blocks
    WHERE user_id = $1 AND blocked_user_id = $2) AS is_blocked;

-- name: ListBlockedUsers :many
SELECT u.id, u.name, b.created_at
FROM users u
JOIN user_blocks b ON u.id = b.blocked_user_id
WHERE b.user_id = $1
ORDER BY b.created_at DESC, b.id DESC;
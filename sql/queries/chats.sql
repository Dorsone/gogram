-- name: GetPrivateChat :one
SELECT id
FROM chats
WHERE direct_key = $1;

-- name: CreatePrivateChat :one
INSERT INTO chats(type, direct_key)
VALUES('private', $1)
ON CONFLICT (direct_key) DO NOTHING
RETURNING id;

-- name: AddChatMember :exec
INSERT INTO chat_members(chat_id, user_id)
VALUES($1, $2);
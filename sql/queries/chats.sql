-- name: GetPrivateChatByDirectKey :one
    SELECT id, type, title, direct_key, created_at, last_message_id
    FROM chats
    WHERE direct_key = $1
    AND type = 'private';

-- name: CreatePrivateChat :one
INSERT INTO chats (type, direct_key)
    VALUES ('private', $1)
    RETURNING id, type, title, direct_key, created_at, last_message_id;

-- name: AddChatMember :exec
INSERT INTO chat_members (chat_id, user_id, role)
    VALUES ($1, $2, 'member')
    ON CONFLICT (chat_id, user_id) DO NOTHING;

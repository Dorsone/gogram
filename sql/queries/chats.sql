-- name: AddPrivateChatMembers :exec
INSERT INTO chat_members (chat_id, user_id) 
VALUES ($1,$2),($1,$3);
-- name: FindPrivateChat :one
SELECT id FROM chats WHERE direct_key = $1;
-- name: CreatePrivateChat :one
INSERT INTO chats(type, direct_key) VALUES('private',$1) RETURNING id;
-- name: CreatePrivateChat :one
INSERT INTO chats (type, direct_key) VALUES ('private', $1) ON CONFLICT (direct_key) DO NOTHING RETURNING id;
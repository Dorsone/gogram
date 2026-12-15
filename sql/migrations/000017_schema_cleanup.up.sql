-- users: автоинкремент id, обязательные поля, timestamptz
ALTER TABLE users ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY;
SELECT setval(pg_get_serial_sequence('users', 'id'), coalesce(max(id), 0) + 1, false) FROM users;

UPDATE users SET created_at = now() WHERE created_at IS NULL;
UPDATE users SET updated_at = now() WHERE updated_at IS NULL;

ALTER TABLE users
    ALTER COLUMN email SET NOT NULL,
    ALTER COLUMN password_hash SET NOT NULL,
    ALTER COLUMN email_verified_at TYPE timestamptz,
    ALTER COLUMN created_at TYPE timestamptz,
    ALTER COLUMN created_at SET DEFAULT now(),
    ALTER COLUMN created_at SET NOT NULL,
    ALTER COLUMN updated_at TYPE timestamptz,
    ALTER COLUMN updated_at SET DEFAULT now(),
    ALTER COLUMN updated_at SET NOT NULL,
    ALTER COLUMN deleted_at TYPE timestamptz;

-- messages: идемпотентность в рамках отправителя, лимит текста, удаление для всех
UPDATE messages SET created_at = now() WHERE created_at IS NULL;
UPDATE messages SET updated_at = now() WHERE updated_at IS NULL;

ALTER TABLE messages
    DROP CONSTRAINT messages_client_msg_uuid_key,
    ADD CONSTRAINT messages_sender_id_client_msg_uuid_key UNIQUE (sender_id, client_msg_uuid),
    ADD CONSTRAINT messages_body_check CHECK (char_length(body) <= 4096),
    ADD COLUMN deleted_at timestamptz,
    ALTER COLUMN created_at TYPE timestamptz,
    ALTER COLUMN created_at SET DEFAULT now(),
    ALTER COLUMN created_at SET NOT NULL,
    ALTER COLUMN updated_at TYPE timestamptz,
    ALTER COLUMN updated_at SET DEFAULT now(),
    ALTER COLUMN updated_at SET NOT NULL,
    ALTER COLUMN edited_at TYPE timestamptz;

-- chats
ALTER TABLE chats
    ALTER COLUMN created_at TYPE timestamptz,
    ADD CONSTRAINT fk_chats_last_message FOREIGN KEY (last_message_id) REFERENCES messages (id) ON DELETE SET NULL;

-- chat_members: имя таблицы как в файле миграции
ALTER TABLE chats_members RENAME TO chat_members;
ALTER INDEX idx_chats_members_user_id RENAME TO idx_chat_members_user_id;
ALTER TABLE chat_members ALTER COLUMN joined_at TYPE timestamptz;

-- pinned_chats: типы как у users.id и chats.id, без дублей
ALTER TABLE pinned_chats
    ALTER COLUMN user_id TYPE bigint,
    ALTER COLUMN chat_id TYPE bigint,
    ADD CONSTRAINT pinned_chats_user_id_chat_id_key UNIQUE (user_id, chat_id);

-- message_user_deletions: только удаление "для себя", удаление для всех переехало в messages.deleted_at
UPDATE messages m
SET deleted_at = d.deleted_for_everyone_at
FROM message_user_deletions d
WHERE d.message_id = m.id
  AND d.deleted_for_everyone_at IS NOT NULL;

ALTER TABLE message_user_deletions
    DROP COLUMN deleted_for_everyone_at,
    ALTER COLUMN user_id TYPE bigint,
    ALTER COLUMN deleted_at TYPE timestamptz,
    ADD CONSTRAINT fk_message_user_deletions_message FOREIGN KEY (message_id) REFERENCES messages (id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_message_user_deletions_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    ADD CONSTRAINT message_user_deletions_message_id_user_id_key UNIQUE (message_id, user_id);

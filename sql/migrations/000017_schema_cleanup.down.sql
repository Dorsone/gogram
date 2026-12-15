ALTER TABLE message_user_deletions
    DROP CONSTRAINT message_user_deletions_message_id_user_id_key,
    DROP CONSTRAINT fk_message_user_deletions_user,
    DROP CONSTRAINT fk_message_user_deletions_message,
    ALTER COLUMN deleted_at TYPE timestamp,
    ALTER COLUMN user_id TYPE integer,
    ADD COLUMN deleted_for_everyone_at timestamp;

ALTER TABLE pinned_chats
    DROP CONSTRAINT pinned_chats_user_id_chat_id_key,
    ALTER COLUMN chat_id TYPE integer,
    ALTER COLUMN user_id TYPE integer;

ALTER TABLE chat_members ALTER COLUMN joined_at TYPE timestamp;
ALTER INDEX idx_chat_members_user_id RENAME TO idx_chats_members_user_id;
ALTER TABLE chat_members RENAME TO chats_members;

ALTER TABLE chats
    DROP CONSTRAINT fk_chats_last_message,
    ALTER COLUMN created_at TYPE timestamp;

ALTER TABLE messages
    DROP COLUMN deleted_at,
    DROP CONSTRAINT messages_body_check,
    DROP CONSTRAINT messages_sender_id_client_msg_uuid_key,
    ADD CONSTRAINT messages_client_msg_uuid_key UNIQUE (client_msg_uuid),
    ALTER COLUMN created_at DROP NOT NULL,
    ALTER COLUMN created_at TYPE timestamp,
    ALTER COLUMN created_at SET DEFAULT CURRENT_TIMESTAMP,
    ALTER COLUMN updated_at DROP NOT NULL,
    ALTER COLUMN updated_at TYPE timestamp,
    ALTER COLUMN updated_at SET DEFAULT CURRENT_TIMESTAMP,
    ALTER COLUMN edited_at TYPE timestamp;

ALTER TABLE users
    ALTER COLUMN deleted_at TYPE timestamp,
    ALTER COLUMN updated_at DROP NOT NULL,
    ALTER COLUMN updated_at DROP DEFAULT,
    ALTER COLUMN updated_at TYPE timestamp,
    ALTER COLUMN created_at DROP NOT NULL,
    ALTER COLUMN created_at DROP DEFAULT,
    ALTER COLUMN created_at TYPE timestamp,
    ALTER COLUMN email_verified_at TYPE timestamp,
    ALTER COLUMN password_hash DROP NOT NULL,
    ALTER COLUMN email DROP NOT NULL;

ALTER TABLE users ALTER COLUMN id DROP IDENTITY;

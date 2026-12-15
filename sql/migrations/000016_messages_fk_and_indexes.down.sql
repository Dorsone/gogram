DROP INDEX IF EXISTS idx_chats_members_user_id;
DROP INDEX IF EXISTS idx_messages_chat_id_id;

ALTER TABLE messages
    DROP CONSTRAINT IF EXISTS fk_messages_reply_to,
    DROP CONSTRAINT IF EXISTS fk_messages_sender,
    DROP CONSTRAINT IF EXISTS fk_messages_chat;

ALTER TABLE chats_members ALTER COLUMN last_read_message_id SET NOT NULL;

ALTER TABLE chats_members ALTER COLUMN last_read_message_id DROP NOT NULL;

ALTER TABLE messages
    ADD CONSTRAINT fk_messages_chat FOREIGN KEY (chat_id) REFERENCES chats (id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_messages_sender FOREIGN KEY (sender_id) REFERENCES users (id),
    ADD CONSTRAINT fk_messages_reply_to FOREIGN KEY (reply_to_id) REFERENCES messages (id) ON DELETE SET NULL;

CREATE INDEX idx_messages_chat_id_id ON messages (chat_id, id DESC);
CREATE INDEX idx_chats_members_user_id ON chats_members (user_id);

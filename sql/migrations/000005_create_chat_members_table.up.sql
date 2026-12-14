CREATE TABLE chats_members
(
    chat_id bigint NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role text NOT NULL DEFAULT 'member' CHECK (role IN ('owner', 'admin', 'member')),
    last_read_message_id bigint NOT NULL REFERENCES messages(id),
    joined_at timestamp NOT NULL DEFAULT now(),
    PRIMARY KEY(chat_id, user_id)
);

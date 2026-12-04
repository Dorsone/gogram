CREATE TABLE pinned_chats (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id INTEGER NOT NULL,
    -- chat_id INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- CONSTRAINT unique_user_chat UNIQUE (user_id, chat_id),


    CONSTRAINT fk_pinned_chats_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE

    -- CONSTRAINT fk_pinned_chats_chat
    --     FOREIGN KEY (chat_id)
    --     REFERENCES chats(id)
    --     ON DELETE CASCADE
);

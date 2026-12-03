CREATE TABLE message_edits (
    "id"          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    "message_id"  bigint NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    "old_content" text NOT NULL CHECK (char_length(trim("old_content")) > 0 AND char_length("old_content") <= 4096),
    "edited_at"   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_message_edits_message_id ON message_edits (message_id);

CREATE TABLE chats (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    type text NOT NULL CHECK(type IN ('private', 'group')),
    title text,
    direct_key text UNIQUE,
    created_at timestamp NOT NULL DEFAULT now(),
    last_message_id bigint
);

CREATE TABLE "messages"
(
    "id"                bigint UNIQUE PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    "client_msg_uuid"   uuid UNIQUE,
    "chat_id"           bigint NOT NULL,
    "sender_id"         bigint NOT NULL,
    "body"              text,
    "reply_to_id"       bigint,
    "created_at"        timestamp DEFAULT CURRENT_TIMESTAMP,
    "updated_at"        timestamp DEFAULT CURRENT_TIMESTAMP,
    "edited_at"         timestamp

    CONSTRAINT "fk_messages_reply"
        FOREIGN KEY ("reply_to_id")
        REFERENCES "messages" ("id")
);

ALTER TABLE "messages"
ADD COLUMN "deleted_for_everyone_at" timestamptz;

CREATE TABLE "message_user_deletions"
(
    "id"         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    "message_id" bigint NOT NULL,
    "user_id"    integer NOT NULL,
    "deleted_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "fk_message_user_deletions_message"
        FOREIGN KEY ("message_id")
        REFERENCES "messages" ("id")
        ON DELETE CASCADE,

    CONSTRAINT "fk_message_user_deletions_user"
        FOREIGN KEY ("user_id")
        REFERENCES "users" ("id")
        ON DELETE CASCADE,

    CONSTRAINT "uq_message_user_deletions"
        UNIQUE ("message_id", "user_id")
);

CREATE INDEX "idx_message_user_deletions_user_id"
ON "message_user_deletions" ("user_id");
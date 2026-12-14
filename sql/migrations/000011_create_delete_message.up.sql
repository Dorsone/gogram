CREATE TABLE "message_user_deletions"
(
    "id"         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    "message_id" bigint NOT NULL,
    "user_id"    integer NOT NULL,
    "deleted_at" timestamp NOT NULL DEFAULT now(),
    "deleted_for_everyone_at" timestamp
);

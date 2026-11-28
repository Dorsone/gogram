CREATE TABLE "users"
(
    "id"                integer UNIQUE PRIMARY KEY,
    "username"          varchar UNIQUE,
    "email"             varchar UNIQUE,
    "email_verified_at" timestamp,
    "password_hash"     varchar,
    "name"              varchar,
    "bio"               varchar,
    "language"          varchar,
    "avatar"            varchar,
    "created_at"        timestamp,
    "updated_at"        timestamp,
    "deleted_at"        timestamp
);
DROP TABLE IF EXISTS "message_user_deletions";

ALTER TABLE "messages"
DROP COLUMN IF EXISTS "deleted_for_everyone_at";
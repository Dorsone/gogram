ALTER TABLE users
ADD COLUMN last_seen_privacy varchar 
NOT NULL 
DEFAULT 'contacts' 
CHECK (last_seen_privacy IN ('everyone', 'contacts', 'nobody'));
INSERT INTO users (email, name)
VALUES (1,'test@example.com', 'Test User');
UPDATE users
SET last_seen_privacy = 'nobody'
WHERE id = 1;

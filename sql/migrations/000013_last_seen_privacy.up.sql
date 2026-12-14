ALTER TABLE users ADD COLUMN last_seen_privacy varchar NOT NULL DEFAULT 'contacts' CHECK (last_seen_privacy IN ('everyone', 'contacts', 'nobody'));

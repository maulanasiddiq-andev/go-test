CREATE UNIQUE INDEX idx_users_name_lower ON users (LOWER(name));
CREATE UNIQUE INDEX idx_users_email_lower ON users (LOWER(email));

UPDATE users SET role_id = 2 WHERE role_id IS NULL;
ALTER TABLE users ALTER COLUMN role_id SET DEFAULT 2;
ALTER TABLE users ALTER COLUMN role_id SET NOT NULL;

-- Tokens are now stored hashed, so old sessions are no longer valid
DELETE FROM sessions;
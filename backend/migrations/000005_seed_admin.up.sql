CREATE EXTENSION IF NOT EXISTS pgcrypto;

INSERT INTO roles (id, name)
VALUES (1, 'admin')
ON CONFLICT DO NOTHING;

-- keep the ID counter in step, so the next new role gets 2
SELECT setval(pg_get_serial_sequence('roles', 'id'), (SELECT MAX(id) FROM roles));

INSERT INTO users (name, email, password, role_id)
VALUES ('alice', 'alice@example.com', crypt('Admin12345', gen_salt('bf', 10)), 1)
ON CONFLICT (email) DO NOTHING;
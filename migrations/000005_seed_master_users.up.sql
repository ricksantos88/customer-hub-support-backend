-- Feature 04 — seed of the two master users. Additive and idempotent (RN03).
--
-- Local-only seed: the bcrypt hash below is for the fixed dev password
-- "master123". This runs as a regular schema migration (migrate up), so no
-- env vars or psql variables are required. Never reuse these credentials
-- outside local development.
INSERT INTO users (name, email, password_hash, document, role, manager_id, active)
VALUES
    ('Wendel',   'wendel@gwtech.com',   '$2a$12$zAVOARZo/RFl80jSOOLPC.dAMqxMWp44ETBnBGvP6IxlldZBMLsAO', '39053344705', 'master', NULL, true),
    ('Gedalias', 'gedalias@gwtech.com', '$2a$12$zAVOARZo/RFl80jSOOLPC.dAMqxMWp44ETBnBGvP6IxlldZBMLsAO', '52998224725', 'master', NULL, true)
ON CONFLICT (email) DO NOTHING;

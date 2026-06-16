-- Feature 02 — users table (identity). Additive only (AGENTS.md §5).
CREATE TABLE IF NOT EXISTS users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name          TEXT NOT NULL CHECK (char_length(name) >= 3),
    email         CITEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    document      TEXT NOT NULL UNIQUE,
    role          TEXT NOT NULL CHECK (role IN ('master','admin','manager','client')),
    manager_id    UUID NULL REFERENCES users(id),
    active        BOOLEAN NOT NULL DEFAULT true,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_users_manager_id ON users(manager_id);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
CREATE INDEX IF NOT EXISTS idx_users_active ON users(active);

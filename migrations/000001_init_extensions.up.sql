-- Feature 01 — base extensions and a health-check table.
-- Migrations are additive only (AGENTS.md §5, spec 01 RN07).

-- pgcrypto provides gen_random_uuid(); citext provides case-insensitive text.
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;

-- Minimal table proving the schema is reachable; readiness uses Ping, not this.
CREATE TABLE IF NOT EXISTS health_check (
    id         SMALLINT PRIMARY KEY DEFAULT 1,
    checked_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT health_check_singleton CHECK (id = 1)
);

INSERT INTO health_check (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

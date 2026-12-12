-- +goose Up
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    status TEXT NOT NULL DEFAULT 'active',
    role TEXT NOT NULL DEFAULT 'user',
    blocked_at TIMESTAMPTZ,
    blocked_reason TEXT,
    blocked_by UUID REFERENCES users(id) ON DELETE SET NULL,
    last_login_at TIMESTAMPTZ,
    last_seen_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_users_status CHECK (status IN ('active', 'blocked', 'deleted')),
    CONSTRAINT chk_users_role CHECK (role IN ('user', 'admin', 'support'))
);

CREATE INDEX IF NOT EXISTS idx_users_non_user_role
    ON users (role)
    WHERE role <> 'user';

-- +goose Down
DROP INDEX IF EXISTS idx_users_non_user_role;
DROP TABLE IF EXISTS users;

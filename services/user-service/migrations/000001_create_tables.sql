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

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    display_name TEXT NOT NULL DEFAULT '',
    avatar_url TEXT,
    birth_date DATE,
    sex TEXT,
    height_cm NUMERIC(5,2),
    timezone TEXT NOT NULL DEFAULT 'Europe/Moscow',
    locale TEXT NOT NULL DEFAULT 'ru',
    daily_kcal_target INT,
    ideal_weight_kg NUMERIC(5,2),
    activity_level TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_profiles_user_id UNIQUE (user_id),
    CONSTRAINT chk_profiles_sex CHECK (sex IS NULL OR sex IN ('male', 'female', 'other')),
    CONSTRAINT chk_profiles_height_cm CHECK (height_cm IS NULL OR (height_cm > 0 AND height_cm <= 300)),
    CONSTRAINT chk_profiles_daily_kcal_target CHECK (daily_kcal_target IS NULL OR daily_kcal_target > 0),
    CONSTRAINT chk_profiles_ideal_weight_kg CHECK (ideal_weight_kg IS NULL OR ideal_weight_kg > 0),
    CONSTRAINT chk_profiles_activity_level CHECK (activity_level IS NULL OR activity_level IN ('sedentary', 'light', 'moderate', 'active'))
);

CREATE INDEX IF NOT EXISTS idx_users_non_user_role
    ON users (role)
    WHERE role <> 'user';

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens(user_id);

CREATE INDEX IF NOT EXISTS idx_profiles_user_id ON profiles(user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_profiles_user_id;

DROP INDEX IF EXISTS idx_refresh_tokens_user_id;

DROP INDEX IF EXISTS idx_users_non_user_role;

DROP TABLE IF EXISTS profiles;

DROP TABLE IF EXISTS refresh_tokens;

DROP TABLE IF EXISTS users;

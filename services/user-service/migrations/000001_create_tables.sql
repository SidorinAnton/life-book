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

CREATE TABLE IF NOT EXISTS settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    notifications_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    notification_channels JSONB NOT NULL DEFAULT '{"telegram": false, "push": false, "email": false}'::jsonb,
    telegram_chat_id TEXT,
    dnd_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    dnd_start_minutes SMALLINT,
    dnd_end_minutes SMALLINT,
    ritual_morning_minutes SMALLINT,
    ritual_evening_minutes SMALLINT,
    ritual_weekly_day SMALLINT,
    units TEXT NOT NULL DEFAULT 'metric',
    privacy TEXT NOT NULL DEFAULT 'private',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_settings_user_id UNIQUE (user_id),
    CONSTRAINT chk_settings_notification_channels_obj CHECK (jsonb_typeof(notification_channels) = 'object'),
    CONSTRAINT chk_settings_dnd_start_minutes CHECK (
        dnd_start_minutes IS NULL OR (dnd_start_minutes BETWEEN 0 AND 1439)
    ),
    CONSTRAINT chk_settings_dnd_end_minutes CHECK (
        dnd_end_minutes IS NULL OR (dnd_end_minutes BETWEEN 0 AND 1439)
    ),
    CONSTRAINT chk_settings_ritual_morning_minutes CHECK (
        ritual_morning_minutes IS NULL OR (ritual_morning_minutes BETWEEN 0 AND 1439)
    ),
    CONSTRAINT chk_settings_ritual_evening_minutes CHECK (
        ritual_evening_minutes IS NULL OR (ritual_evening_minutes BETWEEN 0 AND 1439)
    ),
    CONSTRAINT chk_settings_ritual_weekly_day CHECK (
        ritual_weekly_day IS NULL OR (ritual_weekly_day BETWEEN 1 AND 7)
    ),
    CONSTRAINT chk_settings_units CHECK (units IN ('metric', 'imperial')),
    CONSTRAINT chk_settings_privacy CHECK (privacy IN ('private', 'public', 'shared'))
);

CREATE TABLE IF NOT EXISTS outbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id TEXT NOT NULL UNIQUE,
    event_type TEXT NOT NULL,  -- 'user.registered', 'tag.deleted', ...
    topic TEXT NOT NULL,
    partition_key TEXT NOT NULL,
    payload BYTEA NOT NULL,
    headers JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL DEFAULT 'pending',
    attempts INT NOT NULL DEFAULT 0,
    max_attempts INT NOT NULL DEFAULT 10,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_error TEXT,
    worker_id TEXT,
    locked_until TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ,

    CONSTRAINT chk_outbox_status CHECK (status IN ('pending', 'processing', 'published', 'failed')),
    CONSTRAINT chk_outbox_attempts CHECK (attempts >= 0),
    CONSTRAINT chk_outbox_max_attempts CHECK (max_attempts > 0)
);

CREATE INDEX IF NOT EXISTS idx_outbox_pending
    ON outbox (next_attempt_at)
    WHERE status = 'pending';
CREATE INDEX IF NOT EXISTS idx_outbox_processing
    ON outbox (locked_until)
    WHERE status = 'processing';
CREATE INDEX IF NOT EXISTS idx_outbox_published_at
    ON outbox (published_at)
    WHERE status = 'published';
CREATE INDEX IF NOT EXISTS idx_outbox_partition_key
    ON outbox (partition_key);


CREATE INDEX IF NOT EXISTS idx_users_non_user_role
    ON users (role)
    WHERE role <> 'user';

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens(user_id);

CREATE INDEX IF NOT EXISTS idx_profiles_user_id ON profiles(user_id);

CREATE INDEX IF NOT EXISTS idx_settings_user_id ON settings(user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_settings_user_id;

DROP INDEX IF EXISTS idx_profiles_user_id;

DROP INDEX IF EXISTS idx_refresh_tokens_user_id;

DROP INDEX IF EXISTS idx_users_non_user_role;

DROP INDEX IF EXISTS idx_outbox_partition_key;
DROP INDEX IF EXISTS idx_outbox_published_at;
DROP INDEX IF EXISTS idx_outbox_processing;
DROP INDEX IF EXISTS idx_outbox_pending;

DROP TABLE IF EXISTS outbox;

DROP TABLE IF EXISTS settings;

DROP TABLE IF EXISTS profiles;

DROP TABLE IF EXISTS refresh_tokens;

DROP TABLE IF EXISTS users;

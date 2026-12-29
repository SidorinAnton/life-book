-- +goose Up
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS tags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    name TEXT NOT NULL,
    slug TEXT NOT NULL,
    color TEXT,
    icon TEXT,
    parent_id UUID REFERENCES tags(id) ON DELETE SET NULL,
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_tags_user_slug UNIQUE (user_id, slug),
    CONSTRAINT chk_tags_name_not_blank CHECK (btrim(name) <> ''),
    CONSTRAINT chk_tags_slug_not_blank CHECK (btrim(slug) <> ''),
    CONSTRAINT chk_tags_not_self_parent CHECK (parent_id IS NULL OR parent_id <> id)
);

CREATE TABLE IF NOT EXISTS entity_tags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    entity_type TEXT NOT NULL,
    entity_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_entity_tags_tag_entity UNIQUE (tag_id, entity_type, entity_id),
    CONSTRAINT chk_entity_tags_entity_type_not_blank CHECK (btrim(entity_type) <> '')
);

CREATE TABLE IF NOT EXISTS consumer_inbox (
    consumer_group TEXT NOT NULL,
    event_id       TEXT NOT NULL,
    event_type     TEXT NOT NULL,
    status         TEXT NOT NULL DEFAULT 'processing',
    processed_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (consumer_group, event_id),
    CONSTRAINT chk_consumer_inbox_status CHECK (status IN ('processing', 'processed', 'failed')),
    CONSTRAINT chk_consumer_inbox_group_not_blank CHECK (btrim(consumer_group) <> ''),
    CONSTRAINT chk_consumer_inbox_event_id_not_blank CHECK (btrim(event_id) <> '')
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

CREATE INDEX IF NOT EXISTS idx_tags_user_order
    ON tags (user_id, sort_order, name);

CREATE INDEX IF NOT EXISTS idx_tags_user_parent
    ON tags (user_id, parent_id);

CREATE INDEX IF NOT EXISTS idx_entity_tags_user_entity_type
    ON entity_tags (user_id, entity_type);

CREATE INDEX IF NOT EXISTS idx_entity_tags_entity
    ON entity_tags (entity_type, entity_id);

-- Для cleaner: удаляем processed старше 7 дней
CREATE INDEX IF NOT EXISTS idx_consumer_inbox_processed_at
    ON consumer_inbox (processed_at)
    WHERE status = 'processed' AND processed_at IS NOT NULL;
-- Для диагностики: посмотреть всё по группе
CREATE INDEX IF NOT EXISTS idx_consumer_inbox_group_status
    ON consumer_inbox (consumer_group, status);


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

-- +goose Down
DROP INDEX IF EXISTS idx_consumer_inbox_group_status;
DROP INDEX IF EXISTS idx_consumer_inbox_processed_at;
DROP INDEX IF EXISTS idx_entity_tags_entity;
DROP INDEX IF EXISTS idx_entity_tags_user_entity_type;
DROP INDEX IF EXISTS idx_tags_user_parent;
DROP INDEX IF EXISTS idx_tags_user_order;
DROP INDEX IF EXISTS idx_outbox_partition_key;
DROP INDEX IF EXISTS idx_outbox_published_at;
DROP INDEX IF EXISTS idx_outbox_processing;
DROP INDEX IF EXISTS idx_outbox_pending;

DROP TABLE IF EXISTS outbox;
DROP TABLE IF EXISTS consumer_inbox;
DROP TABLE IF EXISTS entity_tags;
DROP TABLE IF EXISTS tags;

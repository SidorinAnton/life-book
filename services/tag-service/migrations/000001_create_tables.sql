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

CREATE INDEX IF NOT EXISTS idx_tags_user_order
    ON tags (user_id, sort_order, name);

CREATE INDEX IF NOT EXISTS idx_tags_user_parent
    ON tags (user_id, parent_id);

CREATE INDEX IF NOT EXISTS idx_entity_tags_user_entity_type
    ON entity_tags (user_id, entity_type);

CREATE INDEX IF NOT EXISTS idx_entity_tags_entity
    ON entity_tags (entity_type, entity_id);

-- +goose Down
DROP INDEX IF EXISTS idx_entity_tags_entity;
DROP INDEX IF EXISTS idx_entity_tags_user_entity_type;
DROP INDEX IF EXISTS idx_tags_user_parent;
DROP INDEX IF EXISTS idx_tags_user_order;

DROP TABLE IF EXISTS entity_tags;
DROP TABLE IF EXISTS tags;

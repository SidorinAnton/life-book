package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/SidorinAnton/life-book/services/tag-service/internal/model"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrEntityTagNotFound = errors.New("entity tag link not found")
	ErrInvalidEntityTag  = errors.New("invalid entity tag reference")
)

const entityTagColumns = `
	id,
	user_id,
	tag_id,
	entity_type,
	entity_id,
	created_at
`

func scanEntityTag(row pgx.Row) (*model.EntityTag, error) {
	var et model.EntityTag
	err := row.Scan(
		&et.ID,
		&et.UserID,
		&et.TagID,
		&et.EntityType,
		&et.EntityID,
		&et.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &et, nil
}

type EntityTagRepository struct {
	pool *pgxpool.Pool
}

func NewEntityTagRepository(pool *pgxpool.Pool) *EntityTagRepository {
	return &EntityTagRepository{pool: pool}
}

// Attach привязывает тег к сущности и идемпотентно возвращает запись связи:
// если такая связь уже есть, ON CONFLICT DO NOTHING не роняет запрос, а дочитывает существующую строку.
//
// При частых массовых привязках (например, при переиндексации или импорте)
// используют батчи (pgx.Batch) или COPY, чтобы уменьшить число сетевых round-trip до Postgres
func (r *EntityTagRepository) Attach(ctx context.Context, userID, tagID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) (*model.EntityTag, error) {
	const upsertQuery = `
		INSERT INTO entity_tags (user_id, tag_id, entity_type, entity_id)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (tag_id, entity_type, entity_id) DO NOTHING
		RETURNING ` + entityTagColumns

	et, err := scanEntityTag(r.pool.QueryRow(ctx, upsertQuery, userID, tagID, entityType, entityID))
	if err == nil {
		return et, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			// Нарушение внешнего ключа на tags(id) -- передан несуществующий или удалённый tag_id
			return nil, ErrInvalidEntityTag
		}
		return nil, fmt.Errorf("attach entity tag: %w", err)
	}

	const selectExisting = `
		SELECT ` + entityTagColumns + `
		FROM entity_tags
		WHERE tag_id = $1 AND entity_type = $2 AND entity_id = $3
	`
	existing, err := scanEntityTag(r.pool.QueryRow(ctx, selectExisting, tagID, entityType, entityID))
	if err != nil {
		return nil, fmt.Errorf("fetch existing entity tag: %w", err)
	}
	return existing, nil
}

// Detach удаляет связь тега с сущностью у конкретного пользователя
func (r *EntityTagRepository) Detach(ctx context.Context, userID, tagID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) error {
	const query = `
		DELETE FROM entity_tags
		WHERE user_id = $1 AND tag_id = $2 AND entity_type = $3 AND entity_id = $4
	`

	cmdTag, err := r.pool.Exec(ctx, query, userID, tagID, entityType, entityID)
	if err != nil {
		return fmt.Errorf("detach entity tag: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrEntityTagNotFound
	}
	return nil
}

// ListTagsByEntity возвращает все привязанные теги пользователя для конкретной сущности
// (например, все теги goal (entityType) с указанным entity_id)
func (r *EntityTagRepository) ListTagsByEntity(
	ctx context.Context,
	userID uuid.UUID,
	entityType model.EntityType,
	entityID uuid.UUID,
) ([]*model.Tag, error) {
	const query = `
		SELECT
			t.id,
			t.user_id,
			t.name,
			t.slug,
			t.color,
			t.icon,
			t.parent_id,
			t.is_system,
			t.sort_order,
			t.created_at,
			t.updated_at
		FROM entity_tags et
		JOIN tags t ON t.id = et.tag_id AND t.user_id = et.user_id
		WHERE et.user_id = $1 AND et.entity_type = $2 AND et.entity_id = $3
		ORDER BY t.sort_order ASC, t.name ASC
	`

	rows, err := r.pool.Query(ctx, query, userID, entityType, entityID)
	if err != nil {
		return nil, fmt.Errorf("list tags by entity: %w", err)
	}
	defer rows.Close()

	var tags []*model.Tag
	for rows.Next() {
		tag, err := scanTag(rows)
		if err != nil {
			return nil, fmt.Errorf("scan tag for entity: %w", err)
		}
		tags = append(tags, tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tags by entity: %w", err)
	}
	return tags, nil
}

// ListEntitiesByTag возвращает связи сущностей определённого типа, помеченные указанным тегом.
// Например: "все goal (entityType) пользователя, у которых есть тег Здоровье"
func (r *EntityTagRepository) ListEntitiesByTag(
	ctx context.Context,
	userID, tagID uuid.UUID,
	entityType model.EntityType,
) ([]*model.EntityTag, error) {
	const query = `
		SELECT ` + entityTagColumns + `
		FROM entity_tags
		WHERE user_id = $1 AND tag_id = $2 AND entity_type = $3
		ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query, userID, tagID, entityType)
	if err != nil {
		return nil, fmt.Errorf("list entities by tag: %w", err)
	}
	defer rows.Close()

	var links []*model.EntityTag
	for rows.Next() {
		et, err := scanEntityTag(rows)
		if err != nil {
			return nil, fmt.Errorf("scan entity tag row: %w", err)
		}
		links = append(links, et)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate entity tag rows: %w", err)
	}
	return links, nil
}

// UpsertMany пакетно привязывает набор тегов к одной сущности в одной транзакции.
// Используется при асинхронной обработке событий вроде *.created (когда приходит сразу список tag_ids)
func (r *EntityTagRepository) UpsertMany(
	ctx context.Context,
	userID uuid.UUID,
	tagIDs []uuid.UUID,
	entityType model.EntityType,
	entityID uuid.UUID,
) error {
	if len(tagIDs) == 0 {
		return nil
	}

	_, err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) (struct{}, error) {
		const query = `
			INSERT INTO entity_tags (user_id, tag_id, entity_type, entity_id)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (tag_id, entity_type, entity_id) DO NOTHING
		`

		for _, tagID := range tagIDs {
			if _, err := tx.Exec(ctx, query, userID, tagID, entityType, entityID); err != nil {
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) && pgErr.Code == "23503" {
					return struct{}{}, fmt.Errorf("%w: tag_id=%s", ErrInvalidEntityTag, tagID)
				}
				return struct{}{}, fmt.Errorf("upsert entity tag %s: %w", tagID, err)
			}
		}
		return struct{}{}, nil
	})
	return err
}

// SyncForEntity атомарно приводит связи сущности в соответствие с переданным списком tagIDs:
// добавляет недостающие теги и удаляет те, которых больше нет в списке.
// Предназначен для Kafka-консьюмеров событий *.updated.
//
// В реальности для экономии round-trip при больших списках вместо цикла используют
// DELETE ... WHERE NOT (tag_id = ANY($4)) и INSERT ... SELECT UNNEST($4::uuid[])
// ON CONFLICT DO NOTHING — так вся синхронизация укладывается в 2 SQL-запроса внутри транзакции.
func (r *EntityTagRepository) SyncForEntity(
	ctx context.Context,
	userID uuid.UUID,
	tagIDs []uuid.UUID,
	entityType model.EntityType,
	entityID uuid.UUID,
) error {
	_, err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) (struct{}, error) {
		if len(tagIDs) == 0 {
			const deleteAllQuery = `
				DELETE FROM entity_tags
				WHERE user_id = $1 AND entity_type = $2 AND entity_id = $3
			`
			if _, err := tx.Exec(ctx, deleteAllQuery, userID, entityType, entityID); err != nil {
				return struct{}{}, fmt.Errorf("clear entity tags during sync: %w", err)
			}
			return struct{}{}, nil
		}

		// 1. Удаляем все связи этой сущности, которых нет в новом списке tagIDs.
		const deleteRemovedQuery = `
			DELETE FROM entity_tags
			WHERE user_id = $1
			  AND entity_type = $2
			  AND entity_id = $3
			  AND NOT (tag_id = ANY($4))
		`
		if _, err := tx.Exec(ctx, deleteRemovedQuery, userID, entityType, entityID, tagIDs); err != nil {
			return struct{}{}, fmt.Errorf("delete removed entity tags: %w", err)
		}

		// 2. Идемпотентно добавляем недостающие связи.
		const insertQuery = `
			INSERT INTO entity_tags (user_id, tag_id, entity_type, entity_id)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (tag_id, entity_type, entity_id) DO NOTHING
		`
		for _, tagID := range tagIDs {
			if _, err := tx.Exec(ctx, insertQuery, userID, tagID, entityType, entityID); err != nil {
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) && pgErr.Code == "23503" {
					return struct{}{}, fmt.Errorf("%w: tag_id=%s", ErrInvalidEntityTag, tagID)
				}
				return struct{}{}, fmt.Errorf("insert synced entity tag %s: %w", tagID, err)
			}
		}

		return struct{}{}, nil
	})
	return err
}

// DetachAllForEntity удаляет все связи тегов для указанной сущности пользователя.
// Возвращает nil, даже если у сущности не было ни одного тега (идемпотентность для событий *.deleted).
func (r *EntityTagRepository) DetachAllForEntity(
	ctx context.Context,
	userID uuid.UUID,
	entityType model.EntityType,
	entityID uuid.UUID,
) error {
	const query = `
		DELETE FROM entity_tags
		WHERE user_id = $1 AND entity_type = $2 AND entity_id = $3
	`
	if _, err := r.pool.Exec(ctx, query, userID, entityType, entityID); err != nil {
		return fmt.Errorf("detach all entity tags: %w", err)
	}
	return nil
}

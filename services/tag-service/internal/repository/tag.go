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
	ErrTagNotFound      = errors.New("tag not found")
	ErrTagAlreadyExists = errors.New("tag already exists")
	ErrNoTagFields      = errors.New("no tag fields to update")
)

const tagColumns = `
	id,
	user_id,
	name,
	slug,
	color,
	icon,
	parent_id,
	is_system,
	sort_order,
	created_at,
	updated_at
`

type CreateTagParams struct {
	UserID    uuid.UUID
	Name      string
	Slug      string
	Color     *string
	Icon      *string
	ParentID  *uuid.UUID
	IsSystem  bool
	SortOrder int32
}

type UpdateTagParams struct {
	Name      db.Optional[string]
	Slug      db.Optional[string]
	Color     db.Optional[string]
	Icon      db.Optional[string]
	ParentID  db.Optional[uuid.UUID]
	SortOrder db.Optional[int32]
}

func scanTag(row pgx.Row) (*model.Tag, error) {
	var t model.Tag
	err := row.Scan(
		&t.ID,
		&t.UserID,
		&t.Name,
		&t.Slug,
		&t.Color,
		&t.Icon,
		&t.ParentID,
		&t.IsSystem,
		&t.SortOrder,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// ====================== TagRepository ======================

type TagRepository struct {
	pool *pgxpool.Pool
}

func NewTagRepository(pool *pgxpool.Pool) *TagRepository {
	return &TagRepository{pool: pool}
}

func (r *TagRepository) Create(ctx context.Context, params CreateTagParams) (*model.Tag, error) {
	const query = `
		INSERT INTO tags (user_id, name, slug, color, icon, parent_id, is_system, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING ` + tagColumns

	tag, err := scanTag(r.pool.QueryRow(
		ctx,
		query,
		params.UserID,
		params.Name,
		params.Slug,
		params.Color,
		params.Icon,
		params.ParentID,
		params.IsSystem,
		params.SortOrder,
	))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrTagAlreadyExists
		}
		return nil, fmt.Errorf("create tag: %w", err)
	}
	return tag, nil
}

func (r *TagRepository) GetByID(ctx context.Context, userID, tagID uuid.UUID) (*model.Tag, error) {
	const query = `
		SELECT ` + tagColumns + `
		FROM tags
		WHERE user_id = $1 AND id = $2
	`

	tag, err := scanTag(r.pool.QueryRow(ctx, query, userID, tagID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTagNotFound
		}
		return nil, fmt.Errorf("get tag by id: %w", err)
	}
	return tag, nil
}

func (r *TagRepository) ListByUserID(ctx context.Context, userID uuid.UUID) ([]*model.Tag, error) {
	const query = `
		SELECT ` + tagColumns + `
		FROM tags
		WHERE user_id = $1
		ORDER BY sort_order ASC, name ASC, created_at ASC
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list tags by user id: %w", err)
	}
	defer rows.Close()

	var tags []*model.Tag
	for rows.Next() {
		tag, err := scanTag(rows)
		if err != nil {
			return nil, fmt.Errorf("scan tag row: %w", err)
		}
		tags = append(tags, tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tag rows: %w", err)
	}
	return tags, nil
}

func (r *TagRepository) UpdateByID(ctx context.Context, userID, tagID uuid.UUID, params UpdateTagParams) (*model.Tag, error) {
	b := db.NewUpdateBuilder()

	b.AddPtr("name", params.Name.Set, params.Name.Value)
	b.AddPtr("slug", params.Slug.Set, params.Slug.Value)
	b.AddPtr("color", params.Color.Set, params.Color.Value)
	b.AddPtr("icon", params.Icon.Set, params.Icon.Value)
	b.AddPtr("parent_id", params.ParentID.Set, params.ParentID.Value) // TODO check for circular (sleep -> work -> sleep -> work)
	b.AddPtr("sort_order", params.SortOrder.Set, params.SortOrder.Value)

	setClause, args := b.Build()
	if setClause == "" {
		return nil, ErrNoTagFields
	}

	setClause += ", updated_at = NOW()"
	args = append(args, userID, tagID)
	userIdx := b.NextArgIndex()
	tagIdx := userIdx + 1

	query := fmt.Sprintf(
		"UPDATE tags SET %s WHERE user_id = $%d AND id = $%d RETURNING %s",
		setClause, userIdx, tagIdx, tagColumns,
	)

	tag, err := scanTag(r.pool.QueryRow(ctx, query, args...))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTagNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrTagAlreadyExists
		}
		return nil, fmt.Errorf("update tag by id: %w", err)
	}
	return tag, nil
}

// ====================== TagTxRepository ======================

// TagTxRepository выполняет операции над tags строго внутри одной pgx.Tx.
// В реальных проектах для сложных многотабличных транзакций часто делают общий
// хелпер-исполнитель запросов (queryRunner), но явный TagTxRepository проще читать и тестировать.
type TagTxRepository struct {
	tx pgx.Tx
}

// SeedMany идемпотентно засевает системные теги внутри переданной транзакции.
func (r *TagTxRepository) SeedMany(ctx context.Context, items []CreateTagParams) ([]*model.Tag, error) {
	if len(items) == 0 {
		return nil, nil
	}
	if r.tx == nil {
		return nil, errors.New("seed tags: tx is required")
	}
	const query = `
		INSERT INTO tags (user_id, name, slug, color, icon, parent_id, is_system, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (user_id, slug) DO NOTHING
		RETURNING ` + tagColumns

	seeded := make([]*model.Tag, 0, len(items))
	for _, item := range items {
		row := r.tx.QueryRow(
			ctx,
			query,
			item.UserID,
			item.Name,
			item.Slug,
			item.Color,
			item.Icon,
			item.ParentID,
			item.IsSystem,
			item.SortOrder,
		)
		tag, err := scanTag(row)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			return nil, fmt.Errorf("seed tag %q: %w", item.Slug, err)
		}
		seeded = append(seeded, tag)
	}
	return seeded, nil
}

// DeleteByID удаляет тег пользователя строго внутри транзакции.
func (r *TagTxRepository) DeleteByID(ctx context.Context, userID, tagID uuid.UUID) error {
	if r.tx == nil {
		return errors.New("delete tag: tx is required")
	}

	const query = `DELETE FROM tags WHERE user_id = $1 AND id = $2`
	cmdTag, err := r.tx.Exec(ctx, query, userID, tagID)
	if err != nil {
		return fmt.Errorf("delete tag by id: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrTagNotFound
	}
	return nil
}

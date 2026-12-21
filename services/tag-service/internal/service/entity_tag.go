package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/SidorinAnton/life-book/services/tag-service/internal/model"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/repository"
	"github.com/SidorinAnton/life-book/shared/meta"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
)

var (
	ErrEntityTagNotFound = errors.New("entity tag link not found")
	ErrInvalidTagRef     = errors.New("invalid tag reference")
)

// EntityTagStore — минимальный интерфейс репозитория связей, нужный сервису.
type EntityTagStore interface {
	ListTagsByEntity(ctx context.Context, userID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) ([]*model.Tag, error)
	ListEntitiesByTag(ctx context.Context, userID, tagID uuid.UUID, entityType model.EntityType) ([]*model.EntityTag, error)
	UpsertMany(ctx context.Context, userID uuid.UUID, tagIDs []uuid.UUID, entityType model.EntityType, entityID uuid.UUID) error
	SyncForEntity(ctx context.Context, userID uuid.UUID, tagIDs []uuid.UUID, entityType model.EntityType, entityID uuid.UUID) error
	Attach(ctx context.Context, userID, tagID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) (*model.EntityTag, error)
	Detach(ctx context.Context, userID, tagID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) error
	DetachAllForEntity(ctx context.Context, userID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) error
}

// TagOwnershipReader нужен, чтобы при привязке тегов к сущности убедиться,
// что все tag_id действительно существуют и принадлежат user_id.
type TagOwnershipReader interface {
	GetByID(ctx context.Context, userID, tagID uuid.UUID) (*model.Tag, error)
}

type EntityTagService struct {
	links EntityTagStore
	tags  TagOwnershipReader
}

func NewEntityTagService(links EntityTagStore, tags TagOwnershipReader) *EntityTagService {
	return &EntityTagService{links: links, tags: tags}
}

func (s *EntityTagService) ListTagsByEntity(ctx context.Context, entityType model.EntityType, entityID uuid.UUID) ([]*model.Tag, error) {
	userID, err := meta.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := validateEntityType(entityType); err != nil {
		return nil, err
	}
	if entityID == uuid.Nil {
		return nil, fmt.Errorf("%w: invalid entity_id", shaerrors.ErrInvalidInput)
	}

	tags, err := s.links.ListTagsByEntity(ctx, userID, entityType, entityID)
	if err != nil {
		return nil, fmt.Errorf("list tags by entity: %w", err)
	}
	return tags, nil
}

func (s *EntityTagService) ListEntitiesByTag(ctx context.Context, tagID uuid.UUID, entityType model.EntityType) ([]*model.EntityTag, error) {
	userID, err := meta.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}
	if tagID == uuid.Nil {
		return nil, fmt.Errorf("%w: invalid tag_id", shaerrors.ErrInvalidInput)
	}
	if err := validateEntityType(entityType); err != nil {
		return nil, err
	}

	// Проверяем, что тег существует и принадлежит пользователю, чтобы отличать
	// несуществующий/чужой тег от пустого списка сущностей.
	if s.tags == nil {
		return nil, fmt.Errorf("cannot check tag owner")
	}
	if _, err := s.tags.GetByID(ctx, userID, tagID); err != nil {
		if errors.Is(err, repository.ErrTagNotFound) {
			return nil, ErrTagNotFound
		}
		return nil, fmt.Errorf("check tag owner: %w", err)
	}

	// Теперь если не найдем такую связку, то это значит ее просто нет (а не то, что мы смотрим чужие связки)
	links, err := s.links.ListEntitiesByTag(ctx, userID, tagID, entityType)
	if err != nil {
		return nil, fmt.Errorf("list entities by tag: %w", err)
	}
	return links, nil
}

// UpsertManyForEntity идемпотентно привязывает набор тегов к сущности пользователя.
// Предназначен для Kafka-консьюмеров событий *.created / *.completed (с проверкой inbox на уровне воркера).
//
// В реальности при массовом синке событий иногда делают partial-accept
// (логируют битый tag_id и пишут в DLQ/метрику), но для строгой целостности
// на уровне сервиса лучше валидировать владение до записи.
func (s *EntityTagService) UpsertManyForEntity(
	ctx context.Context,
	userID uuid.UUID,
	tagIDs []uuid.UUID,
	entityType model.EntityType,
	entityID uuid.UUID,
) error {
	if userID == uuid.Nil {
		return fmt.Errorf("%w: invalid user_id", shaerrors.ErrInvalidInput)
	}
	if err := validateEntityType(entityType); err != nil {
		return err
	}
	if entityID == uuid.Nil {
		return fmt.Errorf("%w: invalid entity_id", shaerrors.ErrInvalidInput)
	}
	if len(tagIDs) == 0 {
		return nil
	}

	uniqueIDs := make([]uuid.UUID, 0, len(tagIDs))
	seen := make(map[uuid.UUID]struct{}, len(tagIDs))
	for _, id := range tagIDs {
		if id == uuid.Nil {
			return fmt.Errorf("%w: tag_id cannot be nil", shaerrors.ErrInvalidInput)
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}

	if s.tags == nil {
		return fmt.Errorf("cannot check tag owner")
	}
	for _, tagID := range uniqueIDs {
		if _, err := s.tags.GetByID(ctx, userID, tagID); err != nil {
			if errors.Is(err, repository.ErrTagNotFound) {
				return fmt.Errorf("%w: tag_id=%s", ErrInvalidTagRef, tagID)
			}
			return fmt.Errorf("validate tag ownership %s: %w", tagID, err)
		}
	}

	if err := s.links.UpsertMany(ctx, userID, uniqueIDs, entityType, entityID); err != nil {
		if errors.Is(err, repository.ErrInvalidEntityTag) {
			return fmt.Errorf("%w: %w", ErrInvalidTagRef, err)
		}
		return fmt.Errorf("upsert entity tags: %w", err)
	}
	return nil
}

// DetachForEntity удаляет связь тега с сущностью.
func (s *EntityTagService) DetachForEntity(
	ctx context.Context,
	userID, tagID uuid.UUID,
	entityType model.EntityType,
	entityID uuid.UUID,
) error {
	if userID == uuid.Nil {
		return fmt.Errorf("%w: invalid user_id", shaerrors.ErrInvalidInput)
	}
	if tagID == uuid.Nil {
		return fmt.Errorf("%w: invalid tag_id", shaerrors.ErrInvalidInput)
	}
	if err := validateEntityType(entityType); err != nil {
		return err
	}
	if entityID == uuid.Nil {
		return fmt.Errorf("%w: invalid entity_id", shaerrors.ErrInvalidInput)
	}

	if err := s.links.Detach(ctx, userID, tagID, entityType, entityID); err != nil {
		if errors.Is(err, repository.ErrEntityTagNotFound) {
			return ErrEntityTagNotFound
		}
		return fmt.Errorf("detach entity tag: %w", err)
	}
	return nil
}

// SyncForEntity полностью синхронизирует набор тегов сущности по итоговому состоянию tagIDs.
// Предназначен для Kafka-консьюмеров событий *.updated (с проверкой inbox на уровне воркера).
//
// В реальности при получении *.updated проверяют, что событие не устаревшее
// (например, по полю version / occurred_at у сущности), чтобы старое сообщение из Kafka
// не перезаписало более свежий набор тегов.
func (s *EntityTagService) SyncForEntity(
	ctx context.Context,
	userID uuid.UUID,
	tagIDs []uuid.UUID,
	entityType model.EntityType,
	entityID uuid.UUID,
) error {
	if userID == uuid.Nil {
		return fmt.Errorf("%w: invalid user_id", shaerrors.ErrInvalidInput)
	}
	if err := validateEntityType(entityType); err != nil {
		return err
	}
	if entityID == uuid.Nil {
		return fmt.Errorf("%w: invalid entity_id", shaerrors.ErrInvalidInput)
	}

	uniqueIDs := make([]uuid.UUID, 0, len(tagIDs))
	seen := make(map[uuid.UUID]struct{}, len(tagIDs))
	for _, id := range tagIDs {
		if id == uuid.Nil {
			return fmt.Errorf("%w: tag_id cannot be nil", shaerrors.ErrInvalidInput)
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}

	if len(uniqueIDs) > 0 {
		if s.tags == nil {
			return fmt.Errorf("cannot check tag owner")
		}
		for _, tagID := range uniqueIDs {
			if _, err := s.tags.GetByID(ctx, userID, tagID); err != nil {
				if errors.Is(err, repository.ErrTagNotFound) {
					return fmt.Errorf("%w: tag_id=%s", ErrInvalidTagRef, tagID)
				}
				return fmt.Errorf("validate tag ownership %s: %w", tagID, err)
			}
		}
	}

	if err := s.links.SyncForEntity(ctx, userID, uniqueIDs, entityType, entityID); err != nil {
		if errors.Is(err, repository.ErrInvalidEntityTag) {
			return fmt.Errorf("%w: %w", ErrInvalidTagRef, err)
		}
		return fmt.Errorf("sync entity tags: %w", err)
	}
	return nil
}

// DetachAllForEntity снимает все теги с удалённой сущности.
// Предназначен для Kafka-консьюмеров событий *.deleted (с проверкой inbox на уровне воркера).
// Отсутствие связей не считается ошибкой, чтобы повторная доставка события оставалась идемпотентной.
func (s *EntityTagService) DetachAllForEntity(
	ctx context.Context,
	userID uuid.UUID,
	entityType model.EntityType,
	entityID uuid.UUID,
) error {
	if userID == uuid.Nil {
		return fmt.Errorf("%w: invalid user_id", shaerrors.ErrInvalidInput)
	}
	if err := validateEntityType(entityType); err != nil {
		return err
	}
	if entityID == uuid.Nil {
		return fmt.Errorf("%w: invalid entity_id", shaerrors.ErrInvalidInput)
	}

	if err := s.links.DetachAllForEntity(ctx, userID, entityType, entityID); err != nil {
		return fmt.Errorf("detach all entity tags: %w", err)
	}
	return nil
}

func validateEntityType(t model.EntityType) error {
	switch model.EntityType(strings.ToLower(strings.TrimSpace(string(t)))) {
	case model.EntityTypeGoal,
		model.EntityTypeHabit,
		model.EntityTypeNote,
		model.EntityTypeTask,
		model.EntityTypeFoodEntry,
		model.EntityTypeWorkout,
		model.EntityTypeTransaction,
		model.EntityTypeLabResult:
		return nil
	default:
		return fmt.Errorf("%w: unsupported entity_type %q", shaerrors.ErrInvalidInput, t)
	}
}

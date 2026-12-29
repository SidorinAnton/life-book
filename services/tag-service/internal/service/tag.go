package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	tageventsv1 "github.com/SidorinAnton/life-book/proto/events/tag/v1"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/model"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/repository"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/messaging"
	"github.com/SidorinAnton/life-book/shared/meta"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

var (
	ErrTagNotFound      = errors.New("tag not found")
	ErrTagAlreadyExists = errors.New("tag already exists")
	ErrEmptyTagUpdate   = errors.New("empty tag update")
	ErrInvalidTagCycle  = errors.New("tag parent cycle is not allowed")
)

const (
	maxTagNameRunes = 64
	maxTagSlugLen   = 64
	maxTagIconLen   = 64
	maxParentDepth  = 16
)

var (
	hexColorRegex = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)
	slugRegex     = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

// TagStore — минимальный интерфейс репозитория, нужный сервису тегов.
type TagStore interface {
	Create(ctx context.Context, params repository.CreateTagParams) (*model.Tag, error)
	GetByID(ctx context.Context, userID, tagID uuid.UUID) (*model.Tag, error)
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]*model.Tag, error)
	UpdateByID(ctx context.Context, userID, tagID uuid.UUID, params repository.UpdateTagParams) (*model.Tag, error)
}

type CreateTagParams struct {
	Name      string
	Slug      *string
	Color     *string
	Icon      *string
	ParentID  *uuid.UUID
	SortOrder *int32
}

type UpdateTagParams struct {
	Name      db.Optional[string]
	Slug      db.Optional[string]
	Color     db.Optional[string]
	Icon      db.Optional[string]
	ParentID  db.Optional[uuid.UUID]
	SortOrder db.Optional[int32]
}

type ListTagsFilter struct {
	ParentID *uuid.UUID
	IsSystem *bool
}

type TagService struct {
	tags TagStore
	uow  db.Transactor[repository.TagTxScope]
}

func NewTagService(tags TagStore, uow db.Transactor[repository.TagTxScope]) *TagService {
	return &TagService{tags: tags, uow: uow}
}

func (s *TagService) CreateTag(ctx context.Context, params CreateTagParams) (*model.Tag, error) {
	userID, err := meta.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}

	name, err := normalizeAndValidateName(params.Name)
	if err != nil {
		return nil, err
	}

	slug, err := resolveSlugForCreate(name, params.Slug)
	if err != nil {
		return nil, err
	}

	color, err := normalizeAndValidateColor(params.Color)
	if err != nil {
		return nil, err
	}

	icon, err := normalizeAndValidateIcon(params.Icon)
	if err != nil {
		return nil, err
	}

	if params.ParentID != nil {
		if *params.ParentID == uuid.Nil {
			return nil, fmt.Errorf("%w: invalid parent_id", shaerrors.ErrInvalidInput)
		}
		if err := s.validateParentExistsForUser(ctx, userID, *params.ParentID); err != nil {
			return nil, err
		}
	}

	var sortOrder int32
	if params.SortOrder != nil {
		sortOrder = *params.SortOrder
	}

	created, err := s.tags.Create(ctx, repository.CreateTagParams{
		UserID:    userID,
		Name:      name,
		Slug:      slug,
		Color:     color,
		Icon:      icon,
		ParentID:  params.ParentID,
		IsSystem:  false,
		SortOrder: sortOrder,
	})
	if err != nil {
		if errors.Is(err, repository.ErrTagAlreadyExists) {
			return nil, ErrTagAlreadyExists
		}
		return nil, fmt.Errorf("create tag: %w", err)
	}
	return created, nil
}

func (s *TagService) GetTag(ctx context.Context, tagID uuid.UUID) (*model.Tag, error) {
	userID, err := meta.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}
	if tagID == uuid.Nil {
		return nil, fmt.Errorf("%w: invalid tag_id", shaerrors.ErrInvalidInput)
	}

	tag, err := s.tags.GetByID(ctx, userID, tagID)
	if err != nil {
		if errors.Is(err, repository.ErrTagNotFound) {
			return nil, ErrTagNotFound
		}
		return nil, fmt.Errorf("get tag: %w", err)
	}
	return tag, nil
}

func (s *TagService) ListTags(ctx context.Context, filter ListTagsFilter) ([]*model.Tag, error) {
	userID, err := meta.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}

	tags, err := s.tags.ListByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}

	if filter.ParentID == nil && filter.IsSystem == nil {
		return tags, nil
	}

	filtered := make([]*model.Tag, 0, len(tags))
	for _, t := range tags {
		if filter.ParentID != nil {
			if t.ParentID == nil || *t.ParentID != *filter.ParentID {
				continue
			}
		}
		if filter.IsSystem != nil && t.IsSystem != *filter.IsSystem {
			continue
		}
		filtered = append(filtered, t)
	}
	return filtered, nil
}

func (s *TagService) UpdateTag(ctx context.Context, tagID uuid.UUID, params UpdateTagParams) (*model.Tag, error) {
	userID, err := meta.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}
	if tagID == uuid.Nil {
		return nil, fmt.Errorf("%w: invalid tag_id", shaerrors.ErrInvalidInput)
	}

	repoParams, hasAny, err := normalizeAndValidateUpdateTag(params)
	if err != nil {
		return nil, err
	}
	if !hasAny {
		return nil, ErrEmptyTagUpdate
	}

	// Если меняем parent_id на конкретный тег, проверяем владение родителем и отсутствие цикла.
	if repoParams.ParentID.Set && repoParams.ParentID.Value != nil {
		parentID := *repoParams.ParentID.Value
		if parentID == tagID {
			return nil, ErrInvalidTagCycle
		}
		if err := s.validateNoCycle(ctx, userID, tagID, parentID); err != nil {
			return nil, err
		}
	}

	updated, err := s.tags.UpdateByID(ctx, userID, tagID, repoParams)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrTagNotFound):
			return nil, ErrTagNotFound
		case errors.Is(err, repository.ErrTagAlreadyExists):
			return nil, ErrTagAlreadyExists
		case errors.Is(err, repository.ErrNoTagFields):
			return nil, ErrEmptyTagUpdate
		default:
			return nil, fmt.Errorf("update tag: %w", err)
		}
	}
	return updated, nil
}

// DeleteTag идемпотентно (через outbox) оповещает сервисы,
// которым нужен тег, что тег удален (событие tag.deleted)
func (s *TagService) DeleteTag(ctx context.Context, tagID uuid.UUID) error {
	userID, err := meta.ExtractUserID(ctx)
	if err != nil {
		return err
	}
	if tagID == uuid.Nil {
		return fmt.Errorf("%w: invalid tag_id", shaerrors.ErrInvalidInput)
	}

	deletedAt := time.Now().UTC()

	err = s.uow.Do(ctx, func(ctx context.Context, scope repository.TagTxScope) error {
		if err := scope.Tags().DeleteByID(ctx, userID, tagID); err != nil {
			if errors.Is(err, repository.ErrTagNotFound) {
				return ErrTagNotFound
			}
			return fmt.Errorf("delete tag: %w", err)
		}

		eventID, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("generate event_id (uuid v7): %w", err)
		}
		eventIDStr := eventID.String()

		payload, err := proto.Marshal(&tageventsv1.TagDeleted{
			EventId:   eventIDStr,
			UserId:    userID.String(),
			TagId:     tagID.String(),
			DeletedAt: deletedAt.Format(time.RFC3339),
		})
		if err != nil {
			return fmt.Errorf("marshal TagDeleted: %w", err)
		}

		rec := messaging.OutboxRecord{
			EventID:      eventIDStr,
			EventType:    "tag.deleted",
			Topic:        "tag.deleted",
			PartitionKey: userID.String(),
			Payload:      payload,
			Headers:      buildOutboxHeaders(ctx),
			MaxAttempts:  10,
		}

		if err := scope.Outbox().Enqueue(ctx, rec); err != nil {
			return fmt.Errorf("enqueue outbox: %w", err)
		}
		return nil
	})

	if err != nil {
		return err
	}
	return nil
}

func buildOutboxHeaders(ctx context.Context) map[string]string {
	headers := make(map[string]string)
	if ctx == nil {
		return headers
	}
	if reqID, ok := meta.RequestIDFromContext(ctx); ok && reqID != "" {
		headers[meta.RequestID] = reqID
	}
	if traceID, ok := meta.TraceIDFromContext(ctx); ok && traceID != "" {
		headers[meta.TraceID] = traceID
	}
	if spanID, ok := meta.SpanIDFromContext(ctx); ok && spanID != "" {
		headers[meta.SpanID] = spanID
	}
	return headers
}

// SeedSystemTagsForEvent идемпотентно (через transactional inbox) засевает базовые сферы жизни
// для нового пользователя при получении события user.registered.
//
// Вся атомарность (Claim -> SeedMany -> MarkProcessed) живёт внутри s.uow.Do:
//   - если событие уже обрабатывалось (дубль), claimed == false -> ничего не делаем, возвращаем nil;
//   - если SeedMany вернёт ошибку -> транзакция откатывается целиком (и запись из inbox тоже пропадёт);
//   - если всё ок -> коммитятся и теги, и статус 'processed' в consumer_inbox.
//
// Возвращает true, если событие реально обработано, и false, если это был дубль.
func (s *TagService) SeedSystemTagsForEvent(
	ctx context.Context,
	consumerGroup string,
	eventID string,
	eventType string,
	userID uuid.UUID,
) (bool, error) {
	if userID == uuid.Nil {
		return false, fmt.Errorf("%w: invalid user_id", shaerrors.ErrInvalidInput)
	}
	if strings.TrimSpace(consumerGroup) == "" {
		return false, fmt.Errorf("%w: consumer_group is required", shaerrors.ErrInvalidInput)
	}
	if strings.TrimSpace(eventID) == "" {
		return false, fmt.Errorf("%w: event_id is required", shaerrors.ErrInvalidInput)
	}

	items := buildSystemTagSeedItems(userID)
	processed := false

	err := s.uow.Do(ctx, func(ctx context.Context, scope repository.TagTxScope) error {
		claimed, err := scope.Inbox().ClaimTx(ctx, consumerGroup, eventID, eventType)
		if err != nil {
			return fmt.Errorf("inbox claim: %w", err)
		}
		if !claimed {
			// Дубль — выходим без ошибки, транзакция закроется без изменений.
			return nil
		}

		if _, err := scope.Tags().SeedMany(ctx, items); err != nil {
			return fmt.Errorf("seed system tags: %w", err)
		}

		if err := scope.Inbox().MarkProcessedTx(ctx, consumerGroup, eventID, time.Now().UTC()); err != nil {
			return fmt.Errorf("inbox mark processed: %w", err)
		}

		processed = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return processed, nil
}

func buildSystemTagSeedItems(userID uuid.UUID) []repository.CreateTagParams {
	type seedSpec struct {
		name      string
		slug      model.SystemTagSlug
		color     string
		icon      string
		sortOrder int32
	}
	specs := []seedSpec{
		{name: "Здоровье", slug: model.SystemTagHealth, color: "#ef5350", icon: "heart", sortOrder: 10},
		{name: "Развитие", slug: model.SystemTagDevelopment, color: "#42a5f5", icon: "book-open", sortOrder: 20},
		{name: "Финансы", slug: model.SystemTagFinances, color: "#66bb6a", icon: "wallet", sortOrder: 30},
		{name: "Отношения", slug: model.SystemTagRelationships, color: "#ec407a", icon: "users", sortOrder: 40},
		{name: "Быт", slug: model.SystemTagDailyLife, color: "#ffa726", icon: "home", sortOrder: 50},
		{name: "Творчество", slug: model.SystemTagCreativity, color: "#ab47bc", icon: "sparkles", sortOrder: 60},
		{name: "Карьера", slug: model.SystemTagCareer, color: "#26a69a", icon: "briefcase", sortOrder: 70},
	}

	items := make([]repository.CreateTagParams, 0, len(specs))
	for _, sp := range specs {
		slug := string(sp.slug)
		color := sp.color
		icon := sp.icon
		items = append(items, repository.CreateTagParams{
			UserID:    userID,
			Name:      sp.name,
			Slug:      slug,
			Color:     &color,
			Icon:      &icon,
			ParentID:  nil,
			IsSystem:  true,
			SortOrder: sp.sortOrder,
		})
	}
	return items
}

// Делаем запрос GetByID с userID и parentID. Ожидаем, что для этого юзера найдется такой родительский тег
func (s *TagService) validateParentExistsForUser(ctx context.Context, userID, parentID uuid.UUID) error {
	_, err := s.tags.GetByID(ctx, userID, parentID)
	if err != nil {
		if errors.Is(err, repository.ErrTagNotFound) {
			return fmt.Errorf("%w: parent tag not found", shaerrors.ErrInvalidInput)
		}
		return fmt.Errorf("validate parent tag: %w", err)
	}
	return nil
}

// Делаем N запросов GetByID с parentID. Максимальная глубина вложенности -- maxParentDepth.
// В результате либо дойдем до корневого (parent=nil), либо упадем
func (s *TagService) validateNoCycle(ctx context.Context, userID, tagID, candidateParentID uuid.UUID) error {
	visited := map[uuid.UUID]struct{}{
		tagID: {},
	}
	currentID := candidateParentID

	for depth := 0; depth < maxParentDepth; depth++ {
		if _, seen := visited[currentID]; seen {
			// A <- B <- A, после B мы поднялись до A, который уже посещали
			return ErrInvalidTagCycle
		}
		visited[currentID] = struct{}{}

		parent, err := s.tags.GetByID(ctx, userID, currentID)
		if err != nil {
			if errors.Is(err, repository.ErrTagNotFound) {
				return fmt.Errorf("%w: parent tag not found", shaerrors.ErrInvalidInput)
			}
			return fmt.Errorf("check parent cycle: %w", err)
		}
		if parent.ParentID == nil {
			return nil
		}
		currentID = *parent.ParentID
	}
	return ErrInvalidTagCycle
}

func normalizeAndValidateUpdateTag(params UpdateTagParams) (repository.UpdateTagParams, bool, error) {
	var out repository.UpdateTagParams
	hasAny := false

	if params.Name.Set {
		hasAny = true
		if params.Name.Value == nil {
			return out, false, fmt.Errorf("%w: name cannot be null", shaerrors.ErrInvalidInput)
		}
		name, err := normalizeAndValidateName(*params.Name.Value)
		if err != nil {
			return out, false, err
		}
		out.Name = db.Some(name)
	}
	if params.Slug.Set {
		hasAny = true
		if params.Slug.Value == nil {
			return out, false, fmt.Errorf("%w: slug cannot be null", shaerrors.ErrInvalidInput)
		}
		slug, err := normalizeAndValidateSlug(*params.Slug.Value)
		if err != nil {
			return out, false, err
		}
		out.Slug = db.Some(slug)
	}
	if params.Color.Set {
		hasAny = true
		if params.Color.Value == nil {
			out.Color = db.Null[string]()
		} else {
			color, err := normalizeAndValidateColor(params.Color.Value)
			if err != nil {
				return out, false, err
			}
			if color == nil {
				out.Color = db.Null[string]()
			} else {
				out.Color = db.Some(*color)
			}
		}
	}
	if params.Icon.Set {
		hasAny = true
		if params.Icon.Value == nil {
			out.Icon = db.Null[string]()
		} else {
			icon, err := normalizeAndValidateIcon(params.Icon.Value)
			if err != nil {
				return out, false, err
			}
			if icon == nil {
				out.Icon = db.Null[string]()
			} else {
				out.Icon = db.Some(*icon)
			}
		}
	}
	if params.ParentID.Set {
		hasAny = true
		if params.ParentID.Value == nil {
			out.ParentID = db.Null[uuid.UUID]()
		} else {
			if *params.ParentID.Value == uuid.Nil {
				return out, false, fmt.Errorf("%w: invalid parent_id", shaerrors.ErrInvalidInput)
			}
			out.ParentID = db.Some(*params.ParentID.Value)
		}
	}
	if params.SortOrder.Set {
		hasAny = true
		if params.SortOrder.Value == nil {
			return out, false, fmt.Errorf("%w: sort_order cannot be null", shaerrors.ErrInvalidInput)
		}
		out.SortOrder = db.Some(*params.SortOrder.Value)
	}
	return out, hasAny, nil
}

func normalizeAndValidateName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", fmt.Errorf("%w: tag name cannot be empty", shaerrors.ErrInvalidInput)
	}
	if len([]rune(name)) > maxTagNameRunes {
		return "", fmt.Errorf("%w: tag name is too long", shaerrors.ErrInvalidInput)
	}
	return name, nil
}

func resolveSlugForCreate(name string, rawSlug *string) (string, error) {
	if rawSlug != nil {
		trimmed := strings.TrimSpace(*rawSlug)
		if trimmed != "" {
			return normalizeAndValidateSlug(trimmed)
		}
	}
	generated := slugify(name)
	if generated == "" {
		return "", fmt.Errorf("%w: cannot generate slug from name", shaerrors.ErrInvalidInput)
	}
	return normalizeAndValidateSlug(generated)
}

func normalizeAndValidateSlug(raw string) (string, error) {
	slug := strings.ToLower(strings.TrimSpace(raw))
	if slug == "" || len([]rune(slug)) > maxTagSlugLen || !slugRegex.MatchString(slug) {
		return "", fmt.Errorf("%w: invalid slug format", shaerrors.ErrInvalidInput)
	}
	return slug, nil
}

func normalizeAndValidateColor(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	val := strings.TrimSpace(*raw)
	if val == "" {
		return nil, nil
	}
	if !hexColorRegex.MatchString(val) {
		return nil, fmt.Errorf("%w: invalid color hex", shaerrors.ErrInvalidInput)
	}
	lower := strings.ToLower(val)
	return &lower, nil
}

func normalizeAndValidateIcon(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	val := strings.TrimSpace(*raw)
	if val == "" {
		return nil, nil
	}
	if len([]rune(val)) > maxTagIconLen {
		return nil, fmt.Errorf("%w: icon name is too long", shaerrors.ErrInvalidInput)
	}
	return &val, nil
}

// Простая транслитерация/нормализация под slug (для кириллицы без сторонних зависимостей).
// В реальности для богатых slug-правил часто берут готовую библиотеку (например, gosimple/slug).
func slugify(s string) string {
	var b strings.Builder
	prevDash := false

	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		mapped, ok := cyrillicToLatin[r]
		if ok {
			for _, ch := range mapped {
				b.WriteRune(ch)
			}
			prevDash = false
			continue
		}

		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
			continue
		}

		if unicode.IsSpace(r) || r == '-' || r == '_' || r == '/' {
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}

	return strings.Trim(b.String(), "-")
}

var cyrillicToLatin = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "yo",
	'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m",
	'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ф': "f", 'х': "kh", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "shch",
	'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
}

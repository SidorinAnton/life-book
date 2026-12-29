package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/services/tag-service/internal/model"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/repository"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/messaging"
	"github.com/SidorinAnton/life-book/shared/meta"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
)

// В продакшене для генерации моков обычно используют mockery/mockgen или testify/mock
type mockTagStore struct {
	createFn     func(ctx context.Context, params repository.CreateTagParams) (*model.Tag, error)
	getByIDFn    func(ctx context.Context, userID, tagID uuid.UUID) (*model.Tag, error)
	listByUserFn func(ctx context.Context, userID uuid.UUID) ([]*model.Tag, error)
	updateByIDFn func(ctx context.Context, userID, tagID uuid.UUID, params repository.UpdateTagParams) (*model.Tag, error)
	deleteByIDFn func(ctx context.Context, userID, tagID uuid.UUID) error
}

func (m *mockTagStore) Create(ctx context.Context, params repository.CreateTagParams) (*model.Tag, error) {
	if m.createFn == nil {
		return nil, errors.New("unexpected Create call")
	}
	return m.createFn(ctx, params)
}

func (m *mockTagStore) GetByID(ctx context.Context, userID, tagID uuid.UUID) (*model.Tag, error) {
	if m.getByIDFn == nil {
		return nil, repository.ErrTagNotFound
	}
	return m.getByIDFn(ctx, userID, tagID)
}

func (m *mockTagStore) ListByUserID(ctx context.Context, userID uuid.UUID) ([]*model.Tag, error) {
	if m.listByUserFn == nil {
		return nil, errors.New("unexpected ListByUserID call")
	}
	return m.listByUserFn(ctx, userID)
}

func (m *mockTagStore) UpdateByID(ctx context.Context, userID, tagID uuid.UUID, params repository.UpdateTagParams) (*model.Tag, error) {
	if m.updateByIDFn == nil {
		return nil, errors.New("unexpected UpdateByID call")
	}
	return m.updateByIDFn(ctx, userID, tagID, params)
}

func (m *mockTagStore) DeleteByID(ctx context.Context, userID, tagID uuid.UUID) error {
	if m.deleteByIDFn == nil {
		return errors.New("unexpected DeleteByID call")
	}
	return m.deleteByIDFn(ctx, userID, tagID)
}

type mockInboxTxStore struct {
	claimFn         func(ctx context.Context, consumerGroup, eventID, eventType string) (bool, error)
	markProcessedFn func(ctx context.Context, consumerGroup, eventID string, processedAt time.Time) error
}

func (m *mockInboxTxStore) ClaimTx(ctx context.Context, consumerGroup, eventID, eventType string) (bool, error) {
	return m.claimFn(ctx, consumerGroup, eventID, eventType)
}

func (m *mockInboxTxStore) MarkProcessedTx(ctx context.Context, consumerGroup, eventID string, processedAt time.Time) error {
	return m.markProcessedFn(ctx, consumerGroup, eventID, processedAt)
}

type mockOutboxTxStore struct {
	enqueueFn func(ctx context.Context, rec messaging.OutboxRecord) error
}

func (m *mockOutboxTxStore) Enqueue(ctx context.Context, rec messaging.OutboxRecord) error {
	if m.enqueueFn == nil {
		return errors.New("unexpected Enqueue call")
	}
	return m.enqueueFn(ctx, rec)
}

type mockTagTxStore struct {
	seedManyFn func(ctx context.Context, items []repository.CreateTagParams) ([]*model.Tag, error)
	deleteByID func(ctx context.Context, userID, tagID uuid.UUID) error
}

func (m *mockTagTxStore) SeedMany(ctx context.Context, items []repository.CreateTagParams) ([]*model.Tag, error) {
	return m.seedManyFn(ctx, items)
}

func (m *mockTagTxStore) DeleteByID(ctx context.Context, userID, tagID uuid.UUID) error {
	return m.deleteByID(ctx, userID, tagID)
}

type mockTxScope struct {
	inbox  messaging.InboxTxStore
	outbox messaging.OutboxTxStore
	tags   repository.TagTxStore
}

func (s *mockTxScope) Inbox() messaging.InboxTxStore   { return s.inbox }
func (s *mockTxScope) Outbox() messaging.OutboxTxStore { return s.outbox }
func (s *mockTxScope) Tags() repository.TagTxStore     { return s.tags }

type mockUnitOfWork struct {
	doFn func(ctx context.Context, fn func(ctx context.Context, scope repository.TagTxScope) error) error
}

func (u *mockUnitOfWork) Do(ctx context.Context, fn func(ctx context.Context, scope repository.TagTxScope) error) error {
	return u.doFn(ctx, fn)
}

func ctxWithTagUserID(userID uuid.UUID) context.Context {
	return meta.WithUserID(context.Background(), userID.String())
}

func TestTagService_CreateTag_NormalizesAndTransliteratesSlug(t *testing.T) {
	userID := uuid.New()
	parentID := uuid.New()
	ctx := ctxWithTagUserID(userID)

	rawColor := " #EF5350 "
	rawIcon := " heart "
	sortOrder := int32(15)

	store := &mockTagStore{
		getByIDFn: func(ctx context.Context, uid, tagID uuid.UUID) (*model.Tag, error) {
			if uid != userID || tagID != parentID {
				t.Fatalf("unexpected GetByID args: uid=%v tagID=%v", uid, tagID)
			}
			return &model.Tag{ID: parentID, UserID: userID}, nil
		},
		createFn: func(ctx context.Context, params repository.CreateTagParams) (*model.Tag, error) {
			if params.UserID != userID {
				t.Fatalf("UserID: got %v, want %v", params.UserID, userID)
			}
			if params.Name != "Бег по утрам" {
				t.Fatalf("Name: got %q, want %q", params.Name, "Бег по утрам")
			}
			if params.Slug != "beg-po-utram" {
				t.Fatalf("Slug: got %q, want %q", params.Slug, "beg-po-utram")
			}
			if params.Color == nil || *params.Color != "#ef5350" {
				t.Fatalf("Color: got %v, want #ef5350", params.Color)
			}
			if params.Icon == nil || *params.Icon != "heart" {
				t.Fatalf("Icon: got %v, want heart", params.Icon)
			}
			if params.ParentID == nil || *params.ParentID != parentID {
				t.Fatalf("ParentID: got %v, want %v", params.ParentID, parentID)
			}
			if params.IsSystem {
				t.Fatal("IsSystem must be false for user-created tag")
			}
			if params.SortOrder != 15 {
				t.Fatalf("SortOrder: got %d, want 15", params.SortOrder)
			}
			return &model.Tag{
				ID:        uuid.New(),
				UserID:    params.UserID,
				Name:      params.Name,
				Slug:      params.Slug,
				Color:     params.Color,
				Icon:      params.Icon,
				ParentID:  params.ParentID,
				IsSystem:  params.IsSystem,
				SortOrder: params.SortOrder,
			}, nil
		},
	}

	svc := NewTagService(store, &mockUnitOfWork{})
	created, err := svc.CreateTag(ctx, CreateTagParams{
		Name:      "  Бег по утрам  ",
		Color:     &rawColor,
		Icon:      &rawIcon,
		ParentID:  &parentID,
		SortOrder: &sortOrder,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if created.Slug != "beg-po-utram" {
		t.Errorf("Slug: got %q, want %q", created.Slug, "beg-po-utram")
	}
}

func TestTagService_CreateTag_ValidationErrors(t *testing.T) {
	userID := uuid.New()
	ctx := ctxWithTagUserID(userID)

	badColor := "red"
	badSlug := "Bad Slug!"
	longName := strings.Repeat("a", 65)
	nilParent := uuid.Nil
	missingParent := uuid.New()

	tests := []struct {
		name    string
		params  CreateTagParams
		store   *mockTagStore
		wantErr error
	}{
		{
			name:    "empty name",
			params:  CreateTagParams{Name: "   "},
			store:   &mockTagStore{},
			wantErr: shaerrors.ErrInvalidInput,
		},
		{
			name:    "too long name",
			params:  CreateTagParams{Name: longName},
			store:   &mockTagStore{},
			wantErr: shaerrors.ErrInvalidInput,
		},
		{
			name:    "invalid slug",
			params:  CreateTagParams{Name: "Work", Slug: &badSlug},
			store:   &mockTagStore{},
			wantErr: shaerrors.ErrInvalidInput,
		},
		{
			name:    "invalid hex color",
			params:  CreateTagParams{Name: "Work", Color: &badColor},
			store:   &mockTagStore{},
			wantErr: shaerrors.ErrInvalidInput,
		},
		{
			name:    "nil parent_id",
			params:  CreateTagParams{Name: "Work", ParentID: &nilParent},
			store:   &mockTagStore{},
			wantErr: shaerrors.ErrInvalidInput,
		},
		{
			name:   "parent not found for user",
			params: CreateTagParams{Name: "Work", ParentID: &missingParent},
			store: &mockTagStore{
				getByIDFn: func(ctx context.Context, uid, tagID uuid.UUID) (*model.Tag, error) {
					return nil, repository.ErrTagNotFound
				},
			},
			wantErr: shaerrors.ErrInvalidInput,
		},
		{
			name:   "duplicate slug mapped to ErrTagAlreadyExists",
			params: CreateTagParams{Name: "Work"},
			store: &mockTagStore{
				createFn: func(ctx context.Context, params repository.CreateTagParams) (*model.Tag, error) {
					return nil, repository.ErrTagAlreadyExists
				},
			},
			wantErr: ErrTagAlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewTagService(tt.store, &mockUnitOfWork{})
			_, err := svc.CreateTag(ctx, tt.params)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got err %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestTagService_ListTags_Filters(t *testing.T) {
	userID := uuid.New()
	ctx := ctxWithTagUserID(userID)

	parentA := uuid.New()
	parentB := uuid.New()
	isSysTrue := true

	allTags := []*model.Tag{
		{ID: uuid.New(), UserID: userID, Name: "Health", IsSystem: true, ParentID: nil},
		{ID: uuid.New(), UserID: userID, Name: "Cardio", IsSystem: false, ParentID: &parentA},
		{ID: uuid.New(), UserID: userID, Name: "Strength", IsSystem: true, ParentID: &parentA},
		{ID: uuid.New(), UserID: userID, Name: "Tax", IsSystem: false, ParentID: &parentB},
	}

	svc := NewTagService(&mockTagStore{
		listByUserFn: func(ctx context.Context, uid uuid.UUID) ([]*model.Tag, error) {
			return allTags, nil
		},
	}, &mockUnitOfWork{})

	got, err := svc.ListTags(ctx, ListTagsFilter{
		ParentID: &parentA,
		IsSystem: &isSysTrue,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(got) != 1 || got[0].Name != "Strength" {
		t.Fatalf("unexpected filtered tags: %+v", got)
	}
}

func TestTagService_UpdateTag_CycleAndEmptyChecks(t *testing.T) {
	userID := uuid.New()
	ctx := ctxWithTagUserID(userID)
	tagA := uuid.New()
	tagB := uuid.New()
	tagC := uuid.New()

	svc := NewTagService(&mockTagStore{
		getByIDFn: func(ctx context.Context, uid, id uuid.UUID) (*model.Tag, error) {
			switch id {
			case tagC:
				return &model.Tag{ID: tagC, UserID: userID, ParentID: &tagA}, nil
			case tagB:
				return &model.Tag{ID: tagB, UserID: userID, ParentID: &tagC}, nil
			default:
				return nil, repository.ErrTagNotFound
			}
		},
	}, &mockUnitOfWork{})

	_, err := svc.UpdateTag(ctx, tagA, UpdateTagParams{})
	if !errors.Is(err, ErrEmptyTagUpdate) {
		t.Fatalf("empty update: got %v, want %v", err, ErrEmptyTagUpdate)
	}

	_, err = svc.UpdateTag(ctx, tagA, UpdateTagParams{ParentID: db.Some(tagA)})
	if !errors.Is(err, ErrInvalidTagCycle) {
		t.Fatalf("self parent: got %v, want %v", err, ErrInvalidTagCycle)
	}

	_, err = svc.UpdateTag(ctx, tagA, UpdateTagParams{ParentID: db.Some(tagB)})
	if !errors.Is(err, ErrInvalidTagCycle) {
		t.Fatalf("transitive cycle: got %v, want %v", err, ErrInvalidTagCycle)
	}
}

// =====

func TestTagService_DeleteTag_NotFoundAndMissingUser(t *testing.T) {
	tagID := uuid.New()

	svc := NewTagService(&mockTagStore{}, &mockUnitOfWork{})
	if err := svc.DeleteTag(context.Background(), tagID); err == nil {
		t.Fatal("expected error when user_id is missing in context")
	}

	uow := &mockUnitOfWork{
		doFn: func(ctx context.Context, fn func(ctx context.Context, scope repository.TagTxScope) error) error {
			return fn(ctx, &mockTxScope{
				tags: &mockTagTxStore{
					deleteByID: func(ctx context.Context, uid, id uuid.UUID) error {
						return repository.ErrTagNotFound
					},
				},
				outbox: &mockOutboxTxStore{},
			})
		},
	}

	svc = NewTagService(&mockTagStore{}, uow)
	err := svc.DeleteTag(ctxWithTagUserID(uuid.New()), tagID)
	if !errors.Is(err, ErrTagNotFound) {
		t.Fatalf("got err %v, want %v", err, ErrTagNotFound)
	}
}

func TestTagService_SeedSystemTagsForEvent_ClaimsOnceAndSkipsDuplicate(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	eventID := uuid.NewString()
	const consumerGroup = "tag-service.user-registered"

	claimed := make(map[string]bool)
	var marked []string
	var seedCalls int

	inbox := &mockInboxTxStore{
		claimFn: func(ctx context.Context, group, eid, eventType string) (bool, error) {
			if group != consumerGroup {
				t.Fatalf("consumerGroup: got %q, want %q", group, consumerGroup)
			}
			key := group + ":" + eid
			if claimed[key] {
				return false, nil // симулируем дубликат события
			}
			claimed[key] = true
			return true, nil
		},
		markProcessedFn: func(ctx context.Context, group, eid string, processedAt time.Time) error {
			marked = append(marked, group+":"+eid)
			return nil
		},
	}

	tags := &mockTagTxStore{
		seedManyFn: func(ctx context.Context, items []repository.CreateTagParams) ([]*model.Tag, error) {
			seedCalls++
			if len(items) == 0 {
				t.Fatal("expected non-empty system tags")
			}
			return []*model.Tag{{ID: uuid.New()}}, nil
		},
	}

	uow := &mockUnitOfWork{
		doFn: func(ctx context.Context, fn func(ctx context.Context, scope repository.TagTxScope) error) error {
			return fn(ctx, &mockTxScope{
				inbox: inbox,
				tags:  tags,
			})
		},
	}

	svc := NewTagService(&mockTagStore{}, uow)

	if _, err := svc.SeedSystemTagsForEvent(ctx, consumerGroup, eventID, "user.registered", userID); err != nil {
		t.Fatalf("first call: %v", err)
	}
	if _, err := svc.SeedSystemTagsForEvent(ctx, consumerGroup, eventID, "user.registered", userID); err != nil {
		t.Fatalf("duplicate call: %v", err)
	}

	if seedCalls != 1 {
		t.Fatalf("SeedMany calls: got %d, want 1", seedCalls)
	}
	if len(marked) != 1 || marked[0] != consumerGroup+":"+eventID {
		t.Fatalf("unexpected marked events: %+v", marked)
	}
}

func TestTagService_DeleteTag_DeletesAndEnqueuesOutbox(t *testing.T) {
	userID := uuid.New()
	tagID := uuid.New()
	ctx := meta.WithRequestID(ctxWithTagUserID(userID), "req-123")

	var deletedTagID uuid.UUID
	var enqueued messaging.OutboxRecord
	var enqueueCalls int

	outbox := &mockOutboxTxStore{
		enqueueFn: func(ctx context.Context, rec messaging.OutboxRecord) error {
			enqueueCalls++
			enqueued = rec
			return nil
		},
	}

	tags := &mockTagTxStore{
		deleteByID: func(ctx context.Context, uid, id uuid.UUID) error {
			if uid != userID {
				t.Fatalf("userID: got %v, want %v", uid, userID)
			}
			deletedTagID = id
			return nil
		},
	}

	uow := &mockUnitOfWork{
		doFn: func(ctx context.Context, fn func(ctx context.Context, scope repository.TagTxScope) error) error {
			return fn(ctx, &mockTxScope{
				outbox: outbox,
				tags:   tags,
			})
		},
	}

	svc := NewTagService(&mockTagStore{}, uow)
	if err := svc.DeleteTag(ctx, tagID); err != nil {
		t.Fatalf("DeleteTag: %v", err)
	}

	if deletedTagID != tagID {
		t.Fatalf("deleted tagID: got %v, want %v", deletedTagID, tagID)
	}
	if enqueueCalls != 1 {
		t.Fatalf("Enqueue calls: got %d, want 1", enqueueCalls)
	}
	if enqueued.EventType != "tag.deleted" || enqueued.Topic != "tag.deleted" {
		t.Fatalf("unexpected event/topic: %+v", enqueued)
	}
	if enqueued.PartitionKey != userID.String() {
		t.Fatalf("PartitionKey: got %q, want %q", enqueued.PartitionKey, userID.String())
	}
	if len(enqueued.Payload) == 0 {
		t.Fatal("expected non-empty protobuf payload")
	}
	if enqueued.Headers[meta.RequestID] != "req-123" {
		t.Fatalf("request_id header: got %q, want req-123", enqueued.Headers[meta.RequestID])
	}
}

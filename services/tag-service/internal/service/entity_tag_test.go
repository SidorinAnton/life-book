package service

import (
	"context"
	"errors"
	"testing"

	"github.com/SidorinAnton/life-book/services/tag-service/internal/model"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/repository"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
)

type mockEntityTagStore struct {
	listTagsByEntityFn   func(ctx context.Context, userID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) ([]*model.Tag, error)
	listEntitiesByTagFn  func(ctx context.Context, userID, tagID uuid.UUID, entityType model.EntityType) ([]*model.EntityTag, error)
	upsertManyFn         func(ctx context.Context, userID uuid.UUID, tagIDs []uuid.UUID, entityType model.EntityType, entityID uuid.UUID) error
	syncForEntityFn      func(ctx context.Context, userID uuid.UUID, tagIDs []uuid.UUID, entityType model.EntityType, entityID uuid.UUID) error
	attachFn             func(ctx context.Context, userID, tagID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) (*model.EntityTag, error)
	detachFn             func(ctx context.Context, userID, tagID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) error
	detachAllForEntityFn func(ctx context.Context, userID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) error
}

func (m *mockEntityTagStore) ListTagsByEntity(ctx context.Context, userID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) ([]*model.Tag, error) {
	if m.listTagsByEntityFn == nil {
		return nil, errors.New("unexpected ListTagsByEntity call")
	}
	return m.listTagsByEntityFn(ctx, userID, entityType, entityID)
}

func (m *mockEntityTagStore) ListEntitiesByTag(ctx context.Context, userID, tagID uuid.UUID, entityType model.EntityType) ([]*model.EntityTag, error) {
	if m.listEntitiesByTagFn == nil {
		return nil, errors.New("unexpected ListEntitiesByTag call")
	}
	return m.listEntitiesByTagFn(ctx, userID, tagID, entityType)
}

func (m *mockEntityTagStore) UpsertMany(ctx context.Context, userID uuid.UUID, tagIDs []uuid.UUID, entityType model.EntityType, entityID uuid.UUID) error {
	if m.upsertManyFn == nil {
		return errors.New("unexpected UpsertMany call")
	}
	return m.upsertManyFn(ctx, userID, tagIDs, entityType, entityID)
}

func (m *mockEntityTagStore) SyncForEntity(ctx context.Context, userID uuid.UUID, tagIDs []uuid.UUID, entityType model.EntityType, entityID uuid.UUID) error {
	if m.syncForEntityFn == nil {
		return errors.New("unexpected SyncForEntity call")
	}
	return m.syncForEntityFn(ctx, userID, tagIDs, entityType, entityID)
}

func (m *mockEntityTagStore) Attach(ctx context.Context, userID, tagID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) (*model.EntityTag, error) {
	if m.attachFn == nil {
		return nil, errors.New("unexpected Attach call")
	}
	return m.attachFn(ctx, userID, tagID, entityType, entityID)
}

func (m *mockEntityTagStore) Detach(ctx context.Context, userID, tagID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) error {
	if m.detachFn == nil {
		return errors.New("unexpected Detach call")
	}
	return m.detachFn(ctx, userID, tagID, entityType, entityID)
}

func (m *mockEntityTagStore) DetachAllForEntity(ctx context.Context, userID uuid.UUID, entityType model.EntityType, entityID uuid.UUID) error {
	if m.detachAllForEntityFn == nil {
		return errors.New("unexpected DetachAllForEntity call")
	}
	return m.detachAllForEntityFn(ctx, userID, entityType, entityID)
}

func TestEntityTagService_ListTagsByEntity_ValidationAndSuccess(t *testing.T) {
	userID := uuid.New()
	entityID := uuid.New()
	ctx := ctxWithTagUserID(userID)

	// Без user_id в контексте.
	svc := NewEntityTagService(&mockEntityTagStore{}, &mockTagStore{})
	if _, err := svc.ListTagsByEntity(context.Background(), model.EntityTypeGoal, entityID); err == nil {
		t.Fatal("expected error when user_id is missing")
	}

	// Неподдерживаемый entity_type.
	_, err := svc.ListTagsByEntity(ctx, model.EntityType("unknown"), entityID)
	if !errors.Is(err, shaerrors.ErrInvalidInput) {
		t.Fatalf("got %v, want %v", err, shaerrors.ErrInvalidInput)
	}

	// Nil entity_id.
	_, err = svc.ListTagsByEntity(ctx, model.EntityTypeGoal, uuid.Nil)
	if !errors.Is(err, shaerrors.ErrInvalidInput) {
		t.Fatalf("got %v, want %v", err, shaerrors.ErrInvalidInput)
	}

	// Успешный вызов.
	wantTagID := uuid.New()
	svc = NewEntityTagService(&mockEntityTagStore{
		listTagsByEntityFn: func(ctx context.Context, uid uuid.UUID, et model.EntityType, eid uuid.UUID) ([]*model.Tag, error) {
			if uid != userID || et != model.EntityTypeGoal || eid != entityID {
				t.Fatalf("unexpected args: %v %s %v", uid, et, eid)
			}
			return []*model.Tag{{ID: wantTagID, UserID: userID, Name: "Health"}}, nil
		},
	}, &mockTagStore{})

	got, err := svc.ListTagsByEntity(ctx, model.EntityTypeGoal, entityID)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(got) != 1 || got[0].ID != wantTagID {
		t.Fatalf("unexpected tags: %+v", got)
	}
}

func TestEntityTagService_ListEntitiesByTag_ChecksOwnership(t *testing.T) {
	userID := uuid.New()
	tagID := uuid.New()
	ctx := ctxWithTagUserID(userID)

	// Чужой или несуществующий тег должен вернуть ErrTagNotFound, а не пустой список.
	svc := NewEntityTagService(&mockEntityTagStore{
		listEntitiesByTagFn: func(ctx context.Context, uid, tid uuid.UUID, et model.EntityType) ([]*model.EntityTag, error) {
			t.Fatal("ListEntitiesByTag must not be called when tag owner check fails")
			return nil, nil
		},
	}, &mockTagStore{
		getByIDFn: func(ctx context.Context, uid, tid uuid.UUID) (*model.Tag, error) {
			return nil, repository.ErrTagNotFound
		},
	})

	_, err := svc.ListEntitiesByTag(ctx, tagID, model.EntityTypeHabit)
	if !errors.Is(err, ErrTagNotFound) {
		t.Fatalf("got %v, want %v", err, ErrTagNotFound)
	}

	// Успешный кейс.
	svc = NewEntityTagService(&mockEntityTagStore{
		listEntitiesByTagFn: func(ctx context.Context, uid, tid uuid.UUID, et model.EntityType) ([]*model.EntityTag, error) {
			return []*model.EntityTag{{ID: uuid.New(), UserID: uid, TagID: tid, EntityType: et, EntityID: uuid.New()}}, nil
		},
	}, &mockTagStore{
		getByIDFn: func(ctx context.Context, uid, tid uuid.UUID) (*model.Tag, error) {
			return &model.Tag{ID: tid, UserID: uid}, nil
		},
	})

	links, err := svc.ListEntitiesByTag(ctx, tagID, model.EntityTypeHabit)
	if err != nil || len(links) != 1 {
		t.Fatalf("got links=%v err=%v", links, err)
	}
}

func TestEntityTagService_UpsertManyForEntity_DeduplicatesAndValidates(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	entityID := uuid.New()
	tagA := uuid.New()
	tagB := uuid.New()

	// Пустой список — no-op без обращений к store.
	svc := NewEntityTagService(&mockEntityTagStore{}, &mockTagStore{})
	if err := svc.UpsertManyForEntity(ctx, userID, nil, model.EntityTypeNote, entityID); err != nil {
		t.Fatalf("empty upsert: got %v", err)
	}

	// Nil tagID в списке.
	err := svc.UpsertManyForEntity(ctx, userID, []uuid.UUID{tagA, uuid.Nil}, model.EntityTypeNote, entityID)
	if !errors.Is(err, shaerrors.ErrInvalidInput) {
		t.Fatalf("nil tag id: got %v, want %v", err, shaerrors.ErrInvalidInput)
	}

	// Чужой/несуществующий тег.
	svc = NewEntityTagService(&mockEntityTagStore{}, &mockTagStore{
		getByIDFn: func(ctx context.Context, uid, tid uuid.UUID) (*model.Tag, error) {
			if tid == tagB {
				return nil, repository.ErrTagNotFound
			}
			return &model.Tag{ID: tid, UserID: uid}, nil
		},
	})
	err = svc.UpsertManyForEntity(ctx, userID, []uuid.UUID{tagA, tagB}, model.EntityTypeNote, entityID)
	if !errors.Is(err, ErrInvalidTagRef) {
		t.Fatalf("invalid tag ref: got %v, want %v", err, ErrInvalidTagRef)
	}

	// Дедупликация перед UpsertMany.
	checked := 0
	var gotIDs []uuid.UUID
	svc = NewEntityTagService(&mockEntityTagStore{
		upsertManyFn: func(ctx context.Context, uid uuid.UUID, tagIDs []uuid.UUID, et model.EntityType, eid uuid.UUID) error {
			gotIDs = append([]uuid.UUID(nil), tagIDs...)
			return nil
		},
	}, &mockTagStore{
		getByIDFn: func(ctx context.Context, uid, tid uuid.UUID) (*model.Tag, error) {
			checked++
			return &model.Tag{ID: tid, UserID: uid}, nil
		},
	})

	if err := svc.UpsertManyForEntity(ctx, userID, []uuid.UUID{tagA, tagA, tagB, tagA}, model.EntityTypeNote, entityID); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if checked != 2 || len(gotIDs) != 2 {
		t.Fatalf("expected deduplicated 2 tags, checked=%d gotIDs=%v", checked, gotIDs)
	}
}

func TestEntityTagService_SyncAndDetach(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	entityID := uuid.New()
	tagID := uuid.New()

	// Sync с пустым списком (очистка всех тегов сущности) не требует проверки владельца.
	syncCalled := false
	svc := NewEntityTagService(&mockEntityTagStore{
		syncForEntityFn: func(ctx context.Context, uid uuid.UUID, tagIDs []uuid.UUID, et model.EntityType, eid uuid.UUID) error {
			syncCalled = true
			if len(tagIDs) != 0 {
				t.Fatalf("expected empty slice, got %v", tagIDs)
			}
			return nil
		},
		detachFn: func(ctx context.Context, uid, tid uuid.UUID, et model.EntityType, eid uuid.UUID) error {
			return repository.ErrEntityTagNotFound
		},
		detachAllForEntityFn: func(ctx context.Context, uid uuid.UUID, et model.EntityType, eid uuid.UUID) error {
			return nil
		},
	}, nil)

	if err := svc.SyncForEntity(ctx, userID, nil, model.EntityTypeTask, entityID); err != nil || !syncCalled {
		t.Fatalf("sync clear failed: err=%v called=%v", err, syncCalled)
	}

	if err := svc.DetachForEntity(ctx, userID, tagID, model.EntityTypeTask, entityID); !errors.Is(err, ErrEntityTagNotFound) {
		t.Fatalf("detach: got %v, want %v", err, ErrEntityTagNotFound)
	}

	if err := svc.DetachAllForEntity(ctx, userID, model.EntityTypeTask, entityID); err != nil {
		t.Fatalf("detach all: got %v", err)
	}
}

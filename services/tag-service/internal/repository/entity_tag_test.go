package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/SidorinAnton/life-book/services/tag-service/internal/model"
	"github.com/google/uuid"
)

func TestEntityTagRepository_Attach_Sync_List_Detach_And_Cascade(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	tagRepo := NewTagRepository(testPool)
	linkRepo := NewEntityTagRepository(testPool)

	userID := uuid.New()
	entityID := uuid.New()

	tag1, err := tagRepo.Create(ctx, CreateTagParams{UserID: userID, Name: "Tag 1", Slug: "tag-1", SortOrder: 1})
	if err != nil {
		t.Fatalf("create tag1: %v", err)
	}
	tag2, err := tagRepo.Create(ctx, CreateTagParams{UserID: userID, Name: "Tag 2", Slug: "tag-2", SortOrder: 2})
	if err != nil {
		t.Fatalf("create tag2: %v", err)
	}
	tag3, err := tagRepo.Create(ctx, CreateTagParams{UserID: userID, Name: "Tag 3", Slug: "tag-3", SortOrder: 3})
	if err != nil {
		t.Fatalf("create tag3: %v", err)
	}

	// FK-ошибка при привязке несуществующего тега.
	if _, err := linkRepo.Attach(ctx, userID, uuid.New(), model.EntityTypeGoal, entityID); !errors.Is(err, ErrInvalidEntityTag) {
		t.Fatalf("attach missing tag: got %v, want %v", err, ErrInvalidEntityTag)
	}

	// Идемпотентный Attach.
	first, err := linkRepo.Attach(ctx, userID, tag1.ID, model.EntityTypeGoal, entityID)
	if err != nil {
		t.Fatalf("attach tag1: %v", err)
	}
	second, err := linkRepo.Attach(ctx, userID, tag1.ID, model.EntityTypeGoal, entityID)
	if err != nil {
		t.Fatalf("attach tag1 idempotent: %v", err)
	}
	if first.ID != second.ID {
		t.Fatalf("expected same link ID on duplicate attach: %v vs %v", first.ID, second.ID)
	}

	// UpsertMany + ListTagsByEntity.
	if err := linkRepo.UpsertMany(ctx, userID, []uuid.UUID{tag1.ID, tag2.ID}, model.EntityTypeGoal, entityID); err != nil {
		t.Fatalf("UpsertMany: %v", err)
	}
	tags, err := linkRepo.ListTagsByEntity(ctx, userID, model.EntityTypeGoal, entityID)
	if err != nil || len(tags) != 2 {
		t.Fatalf("ListTagsByEntity: len=%d err=%v", len(tags), err)
	}

	// SyncForEntity: убираем tag1, оставляем tag2, добавляем tag3.
	if err := linkRepo.SyncForEntity(ctx, userID, []uuid.UUID{tag2.ID, tag3.ID}, model.EntityTypeGoal, entityID); err != nil {
		t.Fatalf("SyncForEntity: %v", err)
	}
	tags, err = linkRepo.ListTagsByEntity(ctx, userID, model.EntityTypeGoal, entityID)
	if err != nil || len(tags) != 2 {
		t.Fatalf("after sync ListTagsByEntity: len=%d err=%v", len(tags), err)
	}
	for _, tg := range tags {
		if tg.ID == tag1.ID {
			t.Fatal("tag1 should have been removed during SyncForEntity")
		}
	}

	// ListEntitiesByTag.
	links, err := linkRepo.ListEntitiesByTag(ctx, userID, tag2.ID, model.EntityTypeGoal)
	if err != nil || len(links) != 1 || links[0].EntityID != entityID {
		t.Fatalf("ListEntitiesByTag: links=%+v err=%v", links, err)
	}

	// Detach несуществующей связи.
	if err := linkRepo.Detach(ctx, userID, tag1.ID, model.EntityTypeGoal, entityID); !errors.Is(err, ErrEntityTagNotFound) {
		t.Fatalf("Detach missing: got %v, want %v", err, ErrEntityTagNotFound)
	}

	// Каскадное удаление связей при удалении тега.
	if _, err := deleteTagInTx(ctx, t, userID, tag2.ID); err != nil {
		t.Fatalf("DeleteByID tag2: %v", err)
	}
	links, err = linkRepo.ListEntitiesByTag(ctx, userID, tag2.ID, model.EntityTypeGoal)
	if err != nil || len(links) != 0 {
		t.Fatalf("expected cascade delete of entity_tags, got len=%d err=%v", len(links), err)
	}

	// DetachAllForEntity идемпотентен.
	if err := linkRepo.DetachAllForEntity(ctx, userID, model.EntityTypeGoal, entityID); err != nil {
		t.Fatalf("DetachAllForEntity: %v", err)
	}
}

package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/SidorinAnton/life-book/services/tag-service/internal/model"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestTagRepository_CRUD_Hierarchy_And_Isolation(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	repo := NewTagRepository(testPool)
	userA := uuid.New()
	userB := uuid.New()

	color := "#ef5350"
	icon := "heart"

	root, err := repo.Create(ctx, CreateTagParams{
		UserID:    userA,
		Name:      "Здоровье",
		Slug:      "health",
		Color:     &color,
		Icon:      &icon,
		IsSystem:  true,
		SortOrder: 10,
	})
	if err != nil {
		t.Fatalf("Create root: %v", err)
	}

	child, err := repo.Create(ctx, CreateTagParams{
		UserID:    userA,
		Name:      "Бег",
		Slug:      "running",
		ParentID:  &root.ID,
		SortOrder: 20,
	})
	if err != nil {
		t.Fatalf("Create child: %v", err)
	}
	if child.ParentID == nil || *child.ParentID != root.ID {
		t.Fatalf("unexpected child parent_id: %+v", child.ParentID)
	}

	// Уникальность (user_id, slug).
	_, err = repo.Create(ctx, CreateTagParams{
		UserID: userA,
		Name:   "Дубль",
		Slug:   "health",
	})
	if !errors.Is(err, ErrTagAlreadyExists) {
		t.Fatalf("duplicate slug: got %v, want %v", err, ErrTagAlreadyExists)
	}

	// Другой пользователь может иметь тот же slug, но не видит чужие теги.
	otherRoot, err := repo.Create(ctx, CreateTagParams{
		UserID: userB,
		Name:   "Здоровье",
		Slug:   "health",
	})
	if err != nil {
		t.Fatalf("Create userB tag: %v", err)
	}
	if _, err := repo.GetByID(ctx, userA, otherRoot.ID); !errors.Is(err, ErrTagNotFound) {
		t.Fatalf("cross-user GetByID: got %v, want %v", err, ErrTagNotFound)
	}

	// ListByUserID возвращает только теги userA.
	listA, err := repo.ListByUserID(ctx, userA)
	if err != nil || len(listA) != 2 {
		t.Fatalf("ListByUserID: len=%d err=%v", len(listA), err)
	}

	// UpdateByID: частичное обновление и очистка parent_id через Null.
	newName := "Кардио"
	updated, err := repo.UpdateByID(ctx, userA, child.ID, UpdateTagParams{
		Name:     db.Some(newName),
		ParentID: db.Null[uuid.UUID](),
	})
	if err != nil {
		t.Fatalf("UpdateByID: %v", err)
	}
	if updated.Name != "Кардио" || updated.ParentID != nil {
		t.Fatalf("unexpected updated tag: %+v", updated)
	}

	// Пустой UpdateByID.
	if _, err := repo.UpdateByID(ctx, userA, child.ID, UpdateTagParams{}); !errors.Is(err, ErrNoTagFields) {
		t.Fatalf("empty update: got %v, want %v", err, ErrNoTagFields)
	}

	// Удаление родителя должно перевести parent_id у ребёнка в NULL (ON DELETE SET NULL).
	grandChild, err := repo.Create(ctx, CreateTagParams{
		UserID:   userA,
		Name:     "Марафон",
		Slug:     "marathon",
		ParentID: &root.ID,
	})
	if err != nil {
		t.Fatalf("Create grandChild: %v", err)
	}
	if _, err := deleteTagInTx(ctx, t, userA, root.ID); err != nil {
		t.Fatalf("DeleteByID root: %v", err)
	}
	gotGrandChild, err := repo.GetByID(ctx, userA, grandChild.ID)
	if err != nil {
		t.Fatalf("GetByID grandChild: %v", err)
	}
	if gotGrandChild.ParentID != nil {
		t.Fatalf("expected ParentID=nil after ON DELETE SET NULL, got %v", *gotGrandChild.ParentID)
	}
}

func TestTagRepository_SeedManyTx_Idempotent(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	userID := uuid.New()
	color := "#42a5f5"
	icon := "book-open"

	items := []CreateTagParams{
		{UserID: userID, Name: "Развитие", Slug: "development", Color: &color, Icon: &icon, IsSystem: true, SortOrder: 20},
		{UserID: userID, Name: "Финансы", Slug: "finances", Color: &color, Icon: &icon, IsSystem: true, SortOrder: 30},
	}

	first, err := seedManyInTx(ctx, t, items)
	if err != nil || len(first) != 2 {
		t.Fatalf("first SeedMany: len=%d err=%v", len(first), err)
	}

	// Повторный вызов с теми же slug не должен падать и должен вернуть пустой срез новых записей.
	second, err := seedManyInTx(ctx, t, items)
	if err != nil {
		t.Fatalf("second SeedMany: %v", err)
	}
	if len(second) != 0 {
		t.Fatalf("expected 0 newly seeded tags on retry, got %d", len(second))
	}
}

// seedManyInTx — хелпер для теста: открывает tx через db.WithTx и вызывает TagTxRepository.SeedMany.
func seedManyInTx(ctx context.Context, t *testing.T, items []CreateTagParams) ([]*model.Tag, error) {
	t.Helper()
	return db.WithTx(ctx, testPool, func(tx pgx.Tx) ([]*model.Tag, error) {
		txRepo := &TagTxRepository{tx: tx}
		return txRepo.SeedMany(ctx, items)
	})
}

func deleteTagInTx(ctx context.Context, t *testing.T, userID, tagID uuid.UUID) (struct{}, error) {
	t.Helper()
	return db.WithTx(ctx, testPool, func(tx pgx.Tx) (struct{}, error) {
		txRepo := &TagTxRepository{tx: tx}
		return struct{}{}, txRepo.DeleteByID(ctx, userID, tagID)
	})
}

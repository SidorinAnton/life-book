package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/google/uuid"
)

func insertTestProfileRow(t *testing.T, ctx context.Context, userID uuid.UUID, timezone, locale string) {
	t.Helper()
	const q = `
		INSERT INTO profiles (user_id, timezone, locale)
		VALUES ($1, $2, $3)
	`
	if _, err := testPool.Exec(ctx, q, userID, timezone, locale); err != nil {
		t.Fatalf("insert test profile: %v", err)
	}
}

func TestProfileRepository_GetAndUpdateByUserID(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	userID := createTestUser(t, ctx, "profile-owner@example.com")
	insertTestProfileRow(t, ctx, userID, "UTC", "ru")

	repo := NewProfileRepository(testPool)

	got, err := repo.GetByUserID(ctx, userID)
	if err != nil {
		t.Fatalf("GetByUserID failed: %v", err)
	}
	if got.UserID != userID || got.Timezone != "UTC" || got.Locale != "ru" {
		t.Fatalf("unexpected initial profile: %+v", got)
	}

	displayName := "Alice"
	tz := "Europe/Moscow"
	var kcal int32 = 2100
	bd := time.Date(1995, 4, 12, 0, 0, 0, 0, time.UTC)

	updated, err := repo.UpdateByUserID(ctx, userID, UpdateProfileParams{
		DisplayName:     db.Optional[string]{Set: true, Value: &displayName},
		Timezone:        db.Optional[string]{Set: true, Value: &tz},
		DailyKcalTarget: db.Optional[int32]{Set: true, Value: &kcal},
		BirthDate:       db.Optional[time.Time]{Set: true, Value: &bd},
	})
	if err != nil {
		t.Fatalf("UpdateByUserID failed: %v", err)
	}
	if updated.DisplayName != "Alice" || updated.Timezone != "Europe/Moscow" || updated.Locale != "ru" {
		t.Fatalf("unexpected updated profile: %+v", updated)
	}
	if updated.DailyKcalTarget == nil || *updated.DailyKcalTarget != 2100 {
		t.Fatalf("DailyKcalTarget: got %+v, want 2100", updated.DailyKcalTarget)
	}
}

func TestProfileRepository_GetByUserID_NotFound(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	repo := NewProfileRepository(testPool)
	_, err := repo.GetByUserID(ctx, uuid.New())
	if !errors.Is(err, ErrProfileNotFound) {
		t.Fatalf("got err %v, want %v", err, ErrProfileNotFound)
	}
}

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/meta"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
)

type mockProfileStore struct {
	getByUserIDFn    func(ctx context.Context, userID uuid.UUID) (*model.Profile, error)
	updateByUserIDFn func(ctx context.Context, userID uuid.UUID, params repository.UpdateProfileParams) (*model.Profile, error)
}

func (m *mockProfileStore) GetByUserID(ctx context.Context, userID uuid.UUID) (*model.Profile, error) {
	if m.getByUserIDFn == nil {
		return nil, repository.ErrProfileNotFound
	}
	return m.getByUserIDFn(ctx, userID)
}

func (m *mockProfileStore) UpdateByUserID(ctx context.Context, userID uuid.UUID, params repository.UpdateProfileParams) (*model.Profile, error) {
	if m.updateByUserIDFn == nil {
		return nil, repository.ErrProfileNotFound
	}
	return m.updateByUserIDFn(ctx, userID, params)
}

func ctxWithUserID(userID uuid.UUID) context.Context {
	return meta.WithUserID(context.Background(), userID.String())
}

func TestProfileService_GetProfile_Success(t *testing.T) {
	userID := uuid.New()
	ctx := ctxWithUserID(userID)

	users := &mockUserStore{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, Status: model.StatusActive, Role: model.RoleUser}, nil
		},
	}
	store := &mockProfileStore{
		getByUserIDFn: func(ctx context.Context, uid uuid.UUID) (*model.Profile, error) {
			if uid != userID {
				t.Fatalf("userID: got %v, want %v", uid, userID)
			}
			return &model.Profile{
				ID:          uuid.New(),
				UserID:      uid,
				DisplayName: "Alice",
				Timezone:    "Europe/Moscow",
				Locale:      "ru",
			}, nil
		},
	}

	svc := NewProfileService(store, users)
	prof, err := svc.GetProfile(ctx)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if prof.UserID != userID || prof.DisplayName != "Alice" {
		t.Errorf("unexpected profile: %+v", prof)
	}
}

func TestProfileService_GetProfile_BlockedUser(t *testing.T) {
	userID := uuid.New()
	ctx := ctxWithUserID(userID)

	storeCalled := false
	users := &mockUserStore{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, Status: model.StatusBlocked, Role: model.RoleUser}, nil
		},
	}
	store := &mockProfileStore{
		getByUserIDFn: func(ctx context.Context, uid uuid.UUID) (*model.Profile, error) {
			storeCalled = true
			return nil, nil
		},
	}

	svc := NewProfileService(store, users)
	_, err := svc.GetProfile(ctx)
	if !errors.Is(err, shaerrors.ErrUserBlocked) {
		t.Fatalf("got err %v, want %v", err, shaerrors.ErrUserBlocked)
	}
	if storeCalled {
		t.Fatal("profile store must not be called for blocked user")
	}
}

func TestProfileService_GetProfile_NotFound(t *testing.T) {
	userID := uuid.New()
	ctx := ctxWithUserID(userID)

	users := &mockUserStore{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, Status: model.StatusActive, Role: model.RoleUser}, nil
		},
	}
	store := &mockProfileStore{
		getByUserIDFn: func(ctx context.Context, uid uuid.UUID) (*model.Profile, error) {
			return nil, repository.ErrProfileNotFound
		},
	}

	svc := NewProfileService(store, users)
	_, err := svc.GetProfile(ctx)
	if !errors.Is(err, ErrProfileNotFound) {
		t.Fatalf("got err %v, want %v", err, ErrProfileNotFound)
	}
}

func TestProfileService_UpdateProfile_NormalizesAndValidates(t *testing.T) {
	userID := uuid.New()
	ctx := ctxWithUserID(userID)

	rawName := "  Alice  "
	rawTZ := " Europe/Berlin "
	rawLocale := "en-US"
	bd := time.Date(1996, 5, 10, 14, 30, 0, 0, time.FixedZone("custom", 3*3600))
	height := 170.0

	users := &mockUserStore{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, Status: model.StatusActive, Role: model.RoleUser}, nil
		},
	}
	store := &mockProfileStore{
		updateByUserIDFn: func(ctx context.Context, uid uuid.UUID, params repository.UpdateProfileParams) (*model.Profile, error) {
			if uid != userID {
				t.Fatalf("userID: got %v, want %v", uid, userID)
			}
			if params.DisplayName.Value == nil || *params.DisplayName.Value != "Alice" {
				t.Fatalf("DisplayName: got %+v, want Alice", params.DisplayName)
			}
			if params.Timezone.Value == nil || *params.Timezone.Value != "Europe/Berlin" {
				t.Fatalf("Timezone: got %+v, want Europe/Berlin", params.Timezone)
			}
			if params.Locale.Value == nil || *params.Locale.Value != "en" {
				t.Fatalf("Locale: got %+v, want en", params.Locale)
			}
			if params.BirthDate.Value == nil || params.BirthDate.Value.Location() != time.UTC {
				t.Fatalf("expected BirthDate in UTC, got %+v", params.BirthDate)
			}
			return &model.Profile{
				ID:          uuid.New(),
				UserID:      uid,
				DisplayName: *params.DisplayName.Value,
				Timezone:    *params.Timezone.Value,
				Locale:      *params.Locale.Value,
				HeightCM:    &height,
			}, nil
		},
	}

	svc := NewProfileService(store, users)
	updated, err := svc.UpdateProfile(ctx, UpdateProfileParams{
		DisplayName: db.Optional[string]{Set: true, Value: &rawName},
		Timezone:    db.Optional[string]{Set: true, Value: &rawTZ},
		Locale:      db.Optional[string]{Set: true, Value: &rawLocale},
		BirthDate:   db.Optional[time.Time]{Set: true, Value: &bd},
		HeightCM:    db.Optional[float64]{Set: true, Value: &height},
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if updated.DisplayName != "Alice" || updated.Locale != "en" {
		t.Errorf("unexpected updated profile: %+v", updated)
	}
}

func TestProfileService_UpdateProfile_InvalidInput(t *testing.T) {
	userID := uuid.New()
	ctx := ctxWithUserID(userID)

	badTZ := "Not/A_Timezone"
	svc := NewProfileService(&mockProfileStore{}, &mockUserStore{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, Status: model.StatusActive, Role: model.RoleUser}, nil
		},
	})

	_, err := svc.UpdateProfile(ctx, UpdateProfileParams{Timezone: db.Optional[string]{Set: true, Value: &badTZ}})
	if !errors.Is(err, shaerrors.ErrInvalidInput) {
		t.Fatalf("got err %v, want %v", err, shaerrors.ErrInvalidInput)
	}
}

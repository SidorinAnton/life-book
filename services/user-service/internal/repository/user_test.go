package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/google/uuid"
)

func TestUserRepository_CreateAndGet(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	repo := NewUserRepository(testPool)

	created, err := repo.CreateUser(ctx, "alice@example.com", "$2a$04$hashedpassword")
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}
	if created.ID == uuid.Nil {
		t.Fatal("expected non-nil user ID")
	}
	if created.Email != "alice@example.com" {
		t.Errorf("email: got %q, want %q", created.Email, "alice@example.com")
	}
	if created.Status != model.StatusActive {
		t.Errorf("status: got %q, want %q", created.Status, model.StatusActive)
	}
	if created.Role != model.RoleUser {
		t.Errorf("role: got %q, want %q", created.Role, model.RoleUser)
	}
	if created.EmailVerified {
		t.Error("expected email_verified to be false by default")
	}

	// Повторная вставка того же email должна упереться в UNIQUE constraint -> ErrUserAlreadyExists.
	_, err = repo.CreateUser(ctx, "alice@example.com", "$2a$04$anotherhash")
	if !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("duplicate email: got err %v, want %v", err, ErrUserAlreadyExists)
	}

	byEmail, err := repo.GetByEmail(ctx, "alice@example.com")
	if err != nil {
		t.Fatalf("GetByEmail failed: %v", err)
	}
	if byEmail.ID != created.ID {
		t.Errorf("GetByEmail id: got %v, want %v", byEmail.ID, created.ID)
	}

	byID, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if byID.Email != created.Email {
		t.Errorf("GetByID email: got %q, want %q", byID.Email, created.Email)
	}
}

func TestUserRepository_NotFound(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	repo := NewUserRepository(testPool)

	if _, err := repo.GetByEmail(ctx, "missing@example.com"); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("GetByEmail missing: got err %v, want %v", err, ErrUserNotFound)
	}

	if _, err := repo.GetByID(ctx, uuid.New()); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("GetByID missing: got err %v, want %v", err, ErrUserNotFound)
	}
}

func TestUserRepository_UpdateLastLogin(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	repo := NewUserRepository(testPool)
	user, err := repo.CreateUser(ctx, "bob@example.com", "$2a$04$hashedpassword")
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	loggedInAt := time.Now().UTC().Truncate(time.Microsecond)
	if err := repo.UpdateLastLogin(ctx, user.ID, loggedInAt); err != nil {
		t.Fatalf("UpdateLastLogin failed: %v", err)
	}

	updated, err := repo.GetByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if updated.LastLoginAt == nil {
		t.Fatal("expected LastLoginAt to be non-nil")
	}
	if !updated.LastLoginAt.UTC().Equal(loggedInAt) {
		t.Errorf("LastLoginAt: got %v, want %v", updated.LastLoginAt.UTC(), loggedInAt)
	}

	if err := repo.UpdateLastLogin(ctx, uuid.New(), loggedInAt); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("UpdateLastLogin missing user: got err %v, want %v", err, ErrUserNotFound)
	}
}

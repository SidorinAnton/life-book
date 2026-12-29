package repository

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/shared/messaging"
	"github.com/google/uuid"
)

func TestRegistrationUnitOfWork_Do_CommitsAtomicallyWithOutbox(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	uow := NewRegistrationUnitOfWork(testPool)

	userID := uuid.New()
	eventID := uuid.NewString()
	email := "uow-commit@example.com"
	tz := "Europe/Moscow"
	locale := "ru"
	expiresAt := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Microsecond)

	var createdUserID uuid.UUID

	err := uow.Do(ctx, func(ctx context.Context, scope RegistrationTxScope) error {
		// В реальности доменный слой и OutboxTxRepository работают в одной pgx.Tx,
		// поэтому при успехе коммитятся сразу все таблицы (users, refresh_tokens, profiles, settings, outbox).
		user, err := scope.Users().Create(ctx, email, "$2a$04$hashedpassword")
		if err != nil {
			return err
		}
		createdUserID = user.ID

		if _, err := scope.RefreshTokens().Create(ctx, user.ID, "hash-token-uow", expiresAt); err != nil {
			return err
		}
		if _, err := scope.Profiles().Create(ctx, user.ID, &tz, &locale); err != nil {
			return err
		}
		if _, err := scope.Settings().Create(ctx, user.ID); err != nil {
			return err
		}

		return scope.Outbox().Enqueue(ctx, messaging.OutboxRecord{
			EventID:      eventID,
			EventType:    "user.registered",
			Topic:        "user.registered",
			PartitionKey: user.ID.String(),
			Payload:      []byte(`{"ok":true}`),
			Headers:      map[string]string{"x-request-id": "req-uow-1"},
			MaxAttempts:  10,
		})
	})
	if err != nil {
		t.Fatalf("uow.Do failed: %v", err)
	}
	if createdUserID == uuid.Nil {
		t.Fatal("expected non-nil created user ID")
	}

	// Проверяем, что все 5 записей реально закоммитились.
	var count int
	if err := testPool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE id = $1`, createdUserID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("users count=%d err=%v", count, err)
	}
	if err := testPool.QueryRow(ctx, `SELECT COUNT(*) FROM refresh_tokens WHERE user_id = $1`, createdUserID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("refresh_tokens count=%d err=%v", count, err)
	}
	if err := testPool.QueryRow(ctx, `SELECT COUNT(*) FROM profiles WHERE user_id = $1`, createdUserID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("profiles count=%d err=%v", count, err)
	}
	if err := testPool.QueryRow(ctx, `SELECT COUNT(*) FROM settings WHERE user_id = $1`, createdUserID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("settings count=%d err=%v", count, err)
	}

	var topic, status string
	var rawHeaders []byte
	err = testPool.QueryRow(ctx, `
		SELECT topic, status, headers
		FROM outbox
		WHERE event_id = $1
	`, eventID).Scan(&topic, &status, &rawHeaders)
	if err != nil {
		t.Fatalf("query outbox: %v", err)
	}
	if topic != "user.registered" || status != "pending" {
		t.Fatalf("unexpected outbox row: topic=%q status=%q", topic, status)
	}

	var headers map[string]string
	if err := json.Unmarshal(rawHeaders, &headers); err != nil {
		t.Fatalf("unmarshal headers: %v", err)
	}
	if headers["x-request-id"] != "req-uow-1" {
		t.Fatalf("unexpected headers: %+v", headers)
	}
	_ = userID
}

func TestRegistrationUnitOfWork_Do_RollsBackOnOutboxError(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	uow := NewRegistrationUnitOfWork(testPool)

	email := "uow-rollback@example.com"
	expiresAt := time.Now().UTC().Add(24 * time.Hour)
	wantErr := errors.New("forced outbox failure")

	err := uow.Do(ctx, func(ctx context.Context, scope RegistrationTxScope) error {
		user, err := scope.Users().Create(ctx, email, "$2a$04$hashedpassword")
		if err != nil {
			return err
		}
		if _, err := scope.RefreshTokens().Create(ctx, user.ID, "hash-token-rollback", expiresAt); err != nil {
			return err
		}
		if _, err := scope.Profiles().Create(ctx, user.ID, nil, nil); err != nil {
			return err
		}
		if _, err := scope.Settings().Create(ctx, user.ID); err != nil {
			return err
		}

		// Пустой EventID (или намеренная ошибка) должен откатить всю транзакцию,
		// чтобы в БД не осталось ни пользователя, ни токена, ни профиля, ни настроек.
		if err := scope.Outbox().Enqueue(ctx, messaging.OutboxRecord{
			EventID:      "",
			EventType:    "user.registered",
			Topic:        "user.registered",
			PartitionKey: user.ID.String(),
			Payload:      []byte("{}"),
		}); err != nil {
			return err
		}
		return wantErr
	})
	if err == nil {
		t.Fatal("expected error from uow.Do, got nil")
	}

	// Ни одной строки остаться не должно -- откат транзакции сработал.
	for _, table := range []string{"users", "refresh_tokens", "profiles", "settings", "outbox"} {
		var count int
		if err := testPool.QueryRow(ctx, `SELECT COUNT(*) FROM `+table).Scan(&count); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if count != 0 {
			t.Fatalf("expected 0 rows in %s after rollback, got %d", table, count)
		}
	}
}

func TestRegistrationUnitOfWork_Do_DuplicateEmailMapsErrUserAlreadyExists(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	uow := NewRegistrationUnitOfWork(testPool)
	email := "dup-uow@example.com"
	expiresAt := time.Now().UTC().Add(24 * time.Hour)

	registerOnce := func() error {
		return uow.Do(ctx, func(ctx context.Context, scope RegistrationTxScope) error {
			user, err := scope.Users().Create(ctx, email, "$2a$04$hashedpassword")
			if err != nil {
				return err
			}
			if _, err := scope.RefreshTokens().Create(ctx, user.ID, "hash-"+uuid.NewString(), expiresAt); err != nil {
				return err
			}
			if _, err := scope.Profiles().Create(ctx, user.ID, nil, nil); err != nil {
				return err
			}
			if _, err := scope.Settings().Create(ctx, user.ID); err != nil {
				return err
			}
			return scope.Outbox().Enqueue(ctx, messaging.OutboxRecord{
				EventID:      uuid.NewString(),
				EventType:    "user.registered",
				Topic:        "user.registered",
				PartitionKey: user.ID.String(),
				Payload:      []byte("{}"),
			})
		})
	}

	if err := registerOnce(); err != nil {
		t.Fatalf("first registration failed: %v", err)
	}
	if err := registerOnce(); !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("second registration: got err %v, want %v", err, ErrUserAlreadyExists)
	}

	for _, table := range []string{"users", "refresh_tokens", "profiles", "settings", "outbox"} {
		var count int
		if err := testPool.QueryRow(ctx, `SELECT COUNT(*) FROM `+table).Scan(&count); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if count != 1 {
			t.Fatalf("expected 1 row in %s after rolled-back duplicate, got %d", table, count)
		}
	}
}

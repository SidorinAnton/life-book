package repository

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/shared/testkit"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Общий пул соединений для всех интеграционных тестов пакета repository
var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	os.Exit(runRepositoryTests(m))
}

func runRepositoryTests(m *testing.M) int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// В реальности для CI/CD иногда вешают build-тег (например, //go:build integration),
	// чтобы обычные `go test ./...` не требовали Docker, а интеграционные запускались отдельно.
	pg, err := testkit.StartPostgres(ctx, "../../migrations")
	if err != nil {
		fmt.Fprintf(os.Stderr, "start test postgres: %v\n", err)
		return 1
	}
	// os.Exit завершает процесс сразу и не выполняет defer, поэтому cleanup делаем явно до выхода.
	defer func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cleanCancel()
		if closeErr := pg.Close(cleanCtx); closeErr != nil {
			fmt.Fprintf(os.Stderr, "close test postgres: %v\n", closeErr)
		}
	}()

	testPool = pg.Pool
	return m.Run()
}

// resetDB очищает таблицы и сбрасывает последовательности, чтобы каждый тест шёл на чистых данных.
func resetDB(t *testing.T, ctx context.Context) {
	t.Helper()
	// CASCADE очистит и зависимые таблицы (например, refresh_tokens при ON DELETE CASCADE).
	query := `
		TRUNCATE TABLE 
			outbox, 
			settings, 
			profiles, 
			refresh_tokens, 
			users
		RESTART IDENTITY CASCADE
	`
	if _, err := testPool.Exec(ctx, query); err != nil {
		t.Fatalf("truncate tables: %v", err)
	}
}

// createTestUser — общий хелпер для тестов, которым нужен существующий пользователь в БД.
func createTestUser(t *testing.T, ctx context.Context, email string) uuid.UUID {
	t.Helper()
	repo := NewUserRepository(testPool)
	user, err := repo.CreateUser(ctx, email, "$2a$04$hashedpassword")
	if err != nil {
		t.Fatalf("create test user: %v", err)
	}
	return user.ID
}

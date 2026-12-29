package repository

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/shared/testkit"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Общий пул соединений для всех интеграционных тестов пакета repository.
var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	os.Exit(runRepositoryTests(m))
}

func runRepositoryTests(m *testing.M) int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// В реальности для CI/CD часто вешают build-тег (например, //go:build integration),
	pg, err := testkit.StartPostgres(ctx, "../../migrations")
	if err != nil {
		fmt.Fprintf(os.Stderr, "start test postgres: %v\n", err)
		return 1
	}
	// os.Exit завершает процесс сразу и не выполняет defer, поэтому cleanup вызываем явно до выхода.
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

// resetDB очищает таблицы между тестами, чтобы изоляция не зависела от порядка запуска.
func resetDB(t *testing.T, ctx context.Context) {
	t.Helper()
	// entity_tags ссылается на tags через FK; CASCADE гарантирует чистый сброс связей и тегов.
	if _, err := testPool.Exec(ctx, "TRUNCATE TABLE entity_tags, tags, outbox RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate tables: %v", err)
	}
}

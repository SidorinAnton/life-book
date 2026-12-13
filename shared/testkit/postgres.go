package testkit

import (
	"context"
	"fmt"
	"time"

	"github.com/SidorinAnton/life-book/shared/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// Хранит ресурсы поднятого в Docker тестового PostgreSQL
type PostgresInstance struct {
	Pool      *pgxpool.Pool
	DSN       string
	container *tcpostgres.PostgresContainer
}

// Close закрывает пул соединений и останавливает контейнер.
// В реальности при вызове из TestMain важно помнить: os.Exit(m.Run()) завершает процесс
// немедленно и не выполняет отложенные defer, поэтому cleanup нужно вызывать явно
// до os.Exit (или использовать t.Cleanup в обычных тестах).
func (p *PostgresInstance) Close(ctx context.Context) error {
	if p == nil {
		return nil
	}
	if p.Pool != nil {
		p.Pool.Close()
	}
	if p.container != nil {
		if err := p.container.Terminate(ctx); err != nil {
			return fmt.Errorf("terminate postgres container: %w", err)
		}
	}
	return nil
}

// Поднимает изолированный контейнер PostgreSQL через testcontainers-go,
// создаёт pgxpool и накатывает миграции сервиса из migrationsDir.
func StartPostgres(ctx context.Context, migrationsDir string) (*PostgresInstance, error) {
	// В реальности для ускорения локального запуска можно переиспользовать один контейнер
	// на весь пакет через TestMain и сбрасывать таблицы (TRUNCATE) между тестами,
	ctr, err := tcpostgres.Run(
		ctx,
		"postgres:18-alpine",
		tcpostgres.WithDatabase("lifebook_test"),
		tcpostgres.WithUsername("lifebook_test"),
		tcpostgres.WithPassword("lifebook_test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("start postgres container: %w", err)
	}

	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = ctr.Terminate(ctx)
		return nil, fmt.Errorf("get postgres connection string: %w", err)
	}

	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		_ = ctr.Terminate(ctx)
		return nil, fmt.Errorf("create pgx pool for test postgres: %w", err)
	}

	if migrationsDir != "" {
		if err := postgres.RunMigrationCommand(ctx, pool, migrationsDir, "up"); err != nil {
			pool.Close()
			_ = ctr.Terminate(ctx)
			return nil, fmt.Errorf("apply migrations: %w", err)
		}
	}

	return &PostgresInstance{
		Pool:      pool,
		DSN:       dsn,
		container: ctr,
	}, nil
}

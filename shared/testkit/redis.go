package testkit

import (
	"context"
	"fmt"
	"strings"
	"time"

	sharedredis "github.com/SidorinAnton/life-book/shared/redis"
	goredis "github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

// RedisInstance хранит ресурсы поднятого в Docker тестового Redis.
type RedisInstance struct {
	Client    *goredis.Client
	Addr      string
	container *tcredis.RedisContainer
}

// Close закрывает клиент Redis и останавливает контейнер.
// В реальности при вызове из TestMain важно помнить: os.Exit(m.Run()) завершает процесс
// немедленно и не выполняет отложенные defer, поэтому cleanup нужно вызывать явно
// до os.Exit (или использовать t.Cleanup в обычных тестах).
func (r *RedisInstance) Close(ctx context.Context) error {
	if r == nil {
		return nil
	}
	var closeErr error
	if r.Client != nil {
		closeErr = r.Client.Close()
	}
	if r.container != nil {
		if err := r.container.Terminate(ctx); err != nil {
			if closeErr != nil {
				return fmt.Errorf("close redis client (%v) and terminate container: %w", closeErr, err)
			}
			return fmt.Errorf("terminate redis container: %w", err)
		}
	}
	return closeErr
}

// StartRedis поднимает изолированный контейнер Redis через testcontainers-go
// и возвращает готовый клиент go-redis после проверки PING.
func StartRedis(ctx context.Context) (*RedisInstance, error) {
	// В реальности для ускорения тестов можно переиспользовать один контейнер на пакет
	// и очищать ключи / делать FlushDB между тестами, чтобы не тратить время на старт контейнера.
	ctr, err := tcredis.Run(
		ctx,
		"redis:7-alpine",
		testcontainers.WithWaitStrategy(
			wait.ForLog("Ready to accept connections").WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("start redis container: %w", err)
	}

	connStr, err := ctr.ConnectionString(ctx)
	if err != nil {
		_ = ctr.Terminate(ctx)
		return nil, fmt.Errorf("get redis connection string: %w", err)
	}

	// ConnectionString обычно возвращает строку вида "redis://host:port".
	// Приводим к формату "host:port", который ждёт sharedredis.Config.Addr.
	addr := strings.TrimPrefix(connStr, "redis://")

	client, err := sharedredis.NewClient(ctx, sharedredis.RedisConfig{
		Addr: addr,
		DB:   0,
	})
	if err != nil {
		_ = ctr.Terminate(ctx)
		return nil, fmt.Errorf("create redis client for test redis: %w", err)
	}

	return &RedisInstance{
		Client:    client,
		Addr:      addr,
		container: ctr,
	}, nil
}

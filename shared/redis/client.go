package redis

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

// Создаёт клиент go-redis и проверяет доступность сервера через PING.
// В реальности для продакшена здесь также настраивают таймауты операций (DialTimeout, ReadTimeout, WriteTimeout),
// пул соединений (PoolSize, MinIdleConns) и TLS при необходимости.
func NewClient(ctx context.Context, cfg RedisConfig) (*goredis.Client, error) {
	if cfg.Addr == "" {
		return nil, fmt.Errorf("redis addr is required")
	}

	client := goredis.NewClient(&goredis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// Отдельный таймаут на стартовую проверку, чтобы приложение не зависло надолго при недоступном Redis.
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	return client, nil
}

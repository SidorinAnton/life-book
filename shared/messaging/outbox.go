package messaging

import (
	"context"
	"encoding/json"
	"time"
)

type OutboxStatus string

const (
	OutboxPending    OutboxStatus = "pending"
	OutboxProcessing OutboxStatus = "processing"
	OutboxPublished  OutboxStatus = "published"
	OutboxFailed     OutboxStatus = "failed"
)

// OutboxRecord — транспортно-нейтральная запись outbox.
// Хранится в БД сервиса и публикуется relay-воркером в брокер (сейчас Kafka).
type OutboxRecord struct {
	ID            string            `json:"id"`
	EventID       string            `json:"event_id"`
	EventType     string            `json:"event_type"`
	Topic         string            `json:"topic"`
	PartitionKey  string            `json:"partition_key,omitempty"`
	Payload       []byte            `json:"payload"`
	Headers       map[string]string `json:"headers,omitempty"`
	Status        OutboxStatus      `json:"status"`
	Attempts      int               `json:"attempts"`
	MaxAttempts   int               `json:"max_attempts"`
	NextAttemptAt time.Time         `json:"next_attempt_at"`
	LastError     string            `json:"last_error,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	PublishedAt   *time.Time        `json:"published_at,omitempty"`
}

func (r OutboxRecord) HeadersJSON() ([]byte, error) {
	if len(r.Headers) == 0 {
		return []byte("{}"), nil
	}
	return json.Marshal(r.Headers)
}

// OutboxPublisher — минимальный порт транспорта (реализуется обёрткой над kafka.Producer).
type OutboxPublisher interface {
	PublishOutbox(ctx context.Context, rec OutboxRecord) error
}

// OutboxStore — порт хранилища конкретного сервиса (PostgreSQL + FOR UPDATE SKIP LOCKED).
type OutboxStore interface {
	ClaimPending(ctx context.Context, limit int, workerID string) ([]OutboxRecord, error)
	MarkPublished(ctx context.Context, id string, publishedAt time.Time) error
	MarkRetry(ctx context.Context, id string, attempts int, nextAttemptAt time.Time, lastErr string) error
	MarkFailed(ctx context.Context, id string, attempts int, lastErr string) error
}

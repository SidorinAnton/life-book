package messaging

import (
	"context"
	"time"
)

type InboxStatus string

const (
	InboxProcessing InboxStatus = "processing"
	InboxProcessed  InboxStatus = "processed"
	InboxFailed     InboxStatus = "failed"
)

// InboxRecord описывает факт обработки входящего события конкретным consumer group.
type InboxRecord struct {
	ConsumerGroup string      `json:"consumer_group"`
	EventID       string      `json:"event_id"`
	EventType     string      `json:"event_type,omitempty"`
	Status        InboxStatus `json:"status"`
	Attempts      int         `json:"attempts"`
	LastError     string      `json:"last_error,omitempty"`
	ProcessedAt   *time.Time  `json:"processed_at,omitempty"`
}

// InboxStore -- порт идемпотентности конкретного сервиса (PostgreSQL: INSERT ... ON CONFLICT DO NOTHING).
// Claim/MarkProcessed выполняют внутри той же транзакции, что и бизнес-запись,
// либо через lease/timeout для зависших "processing"-записей после падения воркера.
type InboxStore interface {
	// Claim возвращает claimed=true, если событие ещё не обрабатывалось (или lease истёк).
	// Возврат claimed=false означает дубль -- обработчик должен пропустить его без ошибки.
	Claim(ctx context.Context, consumerGroup, eventID, eventType string, leaseUntil time.Time) (claimed bool, err error)
	MarkProcessed(ctx context.Context, consumerGroup, eventID string, processedAt time.Time) error
	MarkFailed(ctx context.Context, consumerGroup, eventID, lastErr string) error
}

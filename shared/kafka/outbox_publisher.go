package kafka

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/SidorinAnton/life-book/shared/messaging"
	"github.com/segmentio/kafka-go"
)

// OutboxPublisher адаптирует *Producer под интерфейс messaging.OutboxPublisher.
type OutboxPublisher struct {
	producer *Producer
}

func NewOutboxPublisher(producer *Producer) (*OutboxPublisher, error) {
	if producer == nil {
		return nil, errors.New("kafka outbox publisher: producer is required")
	}
	return &OutboxPublisher{producer: producer}, nil
}

func (p *OutboxPublisher) PublishOutbox(ctx context.Context, rec messaging.OutboxRecord) error {
	meta := MessageMeta{
		EventID:   rec.EventID,
		EventType: rec.EventType,
	}

	extraHeaders := make([]kafka.Header, 0, len(rec.Headers))
	if len(rec.Headers) > 0 {
		keys := make([]string, 0, len(rec.Headers))
		for k := range rec.Headers {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, k := range keys {
			key := strings.ToLower(strings.TrimSpace(k))
			val := strings.TrimSpace(rec.Headers[k])
			if key == "" || val == "" {
				continue
			}
			switch key {
			case HeaderEventID:
				if meta.EventID == "" {
					meta.EventID = val
				}
			case HeaderEventType:
				if meta.EventType == "" {
					meta.EventType = val
				}
			case meta.RequestID:
				meta.RequestID = val
			case meta.TraceID:
				meta.TraceID = val
			case meta.SpanID:
				meta.SpanID = val
			case HeaderSchemaType:
				meta.ContentType = val
			default:
				extraHeaders = append(extraHeaders, kafka.Header{
					Key:   key,
					Value: []byte(val),
				})
			}
		}
	}

	var keyBytes []byte
	if rec.PartitionKey != "" {
		keyBytes = []byte(rec.PartitionKey)
	}

	return p.producer.Publish(ctx, PublishMessage{
		Topic:   rec.Topic,
		Key:     keyBytes,
		Value:   rec.Payload,
		Meta:    meta,
		Headers: extraHeaders,
	})
}

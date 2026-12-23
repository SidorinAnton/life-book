package kafka

import (
	"context"
	"strings"

	"github.com/SidorinAnton/life-book/shared/meta"
	"github.com/segmentio/kafka-go"
)

// Стандартные имена заголовков Kafka для трассировки и идемпотентности.
// В реальных проектах поверх этого часто добавляют W3C TraceContext (traceparent/tracestate)
// и CloudEvents-атрибуты, чтобы связывать брокер с OpenTelemetry Collector и Tempo.
const (
	HeaderEventID     = "x-event-id"
	HeaderEventType   = "x-event-type"
	HeaderSchemaType  = "content-type"
	HeaderAttempt     = "x-attempt"
	HeaderOriginTopic = "x-origin-topic"
)

// MessageMeta хранит метаданные события, которые удобно сохранять в outbox.headers
// и восстанавливать при публикации в Kafka и чтении в консьюмере.
type MessageMeta struct {
	EventID     string `json:"event_id,omitempty"`
	EventType   string `json:"event_type,omitempty"`
	RequestID   string `json:"request_id,omitempty"`
	TraceID     string `json:"trace_id,omitempty"`
	SpanID      string `json:"span_id,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	Attempt     string `json:"attempt,omitempty"`
	OriginTopic string `json:"origin_topic,omitempty"`
}

// ToKafkaHeaders конвертирует MessageMeta в слайс заголовков kafka.Header,
// отбрасывая пустые значения, чтобы не засорять wire-формат.
func (m MessageMeta) ToKafkaHeaders() []kafka.Header {
	headers := make([]kafka.Header, 0, 8)
	appendHeader := func(key, val string) {
		trimmed := strings.TrimSpace(val)
		if trimmed == "" {
			return
		}
		headers = append(headers, kafka.Header{
			Key:   key,
			Value: []byte(trimmed),
		})
	}

	appendHeader(HeaderEventID, m.EventID)
	appendHeader(HeaderEventType, m.EventType)
	appendHeader(meta.RequestID, m.RequestID)
	appendHeader(meta.TraceID, m.TraceID)
	appendHeader(meta.SpanID, m.SpanID)
	appendHeader(HeaderSchemaType, m.ContentType)
	appendHeader(HeaderAttempt, m.Attempt)
	appendHeader(HeaderOriginTopic, m.OriginTopic)

	return headers
}

// MetaFromContext извлекает сквозные идентификаторы из контекста запроса/gRPC.
func MetaFromContext(ctx context.Context, eventID, eventType string) MessageMeta {
	msgMeta := MessageMeta{
		EventID:   strings.TrimSpace(eventID),
		EventType: strings.TrimSpace(eventType),
	}

	if ctx == nil {
		return msgMeta
	}

	reqID, ok := meta.RequestIDFromContext(ctx)
	if ok && strings.TrimSpace(reqID) != "" {
		msgMeta.RequestID = reqID
	}

	traceID, ok := meta.TraceIDFromContext(ctx)
	if ok && strings.TrimSpace(traceID) != "" {
		msgMeta.TraceID = traceID
	}

	spanID, ok := meta.SpanIDFromContext(ctx)
	if ok && strings.TrimSpace(spanID) != "" {
		msgMeta.SpanID = spanID
	}

	return msgMeta
}

// MetaFromHeaders читает метаданные из заголовков входящего kafka.Message.
func MetaFromHeaders(headers []kafka.Header) MessageMeta {
	var out MessageMeta
	for _, h := range headers {
		key := strings.ToLower(strings.TrimSpace(h.Key))
		val := strings.TrimSpace(string(h.Value))
		if val == "" {
			continue
		}

		switch key {
		case HeaderEventID:
			out.EventID = val
		case HeaderEventType:
			out.EventType = val
		case meta.RequestID:
			out.RequestID = val
		case meta.TraceID:
			out.TraceID = val
		case meta.SpanID:
			out.SpanID = val
		case HeaderSchemaType:
			out.ContentType = val
		case HeaderAttempt:
			out.Attempt = val
		case HeaderOriginTopic:
			out.OriginTopic = val
		}
	}
	return out
}

// ContextWithMeta кладёт request_id / trace_id / span_id из сообщения в контекст
// для консьюмера (чтобы логи и дальнейшие вызовы сохраняли связь с исходным запросом).
func ContextWithMeta(ctx context.Context, m MessageMeta) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if m.RequestID != "" {
		ctx = meta.WithRequestID(ctx, m.RequestID)
	}
	if m.TraceID != "" {
		ctx = meta.WithTraceID(ctx, m.TraceID)
	}
	if m.SpanID != "" {
		ctx = meta.WithSpanID(ctx, m.SpanID)
	}
	return ctx
}

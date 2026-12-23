package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)

// PublishMessage описывает одно событие для отправки в Kafka.
type PublishMessage struct {
	Topic   string
	Key     []byte // обычно user_id в строковом виде для детерминированного партиционирования
	Value   []byte // Protobuf payload (или JSON для debug-топика)
	Meta    MessageMeta
	Headers []kafka.Header // дополнительные заголовки при необходимости
}

// DLQMessage описывает структуру сообщения для топика *.dlq.
type DLQMessage struct {
	OriginalTopic string         `json:"original_topic"`
	EventID       string         `json:"event_id"`
	Error         string         `json:"error"`
	Attempts      int            `json:"attempts"`
	Payload       map[string]any `json:"payload,omitempty"`
	RawPayloadB64 []byte         `json:"raw_payload,omitempty"`
	FailedAt      time.Time      `json:"failed_at"`
}

// Producer — потокобезопасная обёртка над kafka.Writer для публикации событий,
// DLQ-сообщений и опциональных debug-копий в JSON.
// В реальных проектах поверх продюсера часто вешают Prometheus-метрики (latency, errors, bytes)
// и переиспользуют соединения через клиент уровня пула брокеров (например, franz-go),
// потому что kafka.Writer на каждый топик держит своё состояние/буферы.
type Producer struct {
	cfg    Config
	logger *slog.Logger

	mu      sync.RWMutex
	writers map[string]*kafka.Writer
	closed  bool
}

func NewProducer(cfg Config, logger *slog.Logger) (*Producer, error) {
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("kafka producer: brokers list is empty")
	}
	if logger == nil {
		logger = slog.Default()
	}

	return &Producer{
		cfg:     cfg,
		logger:  logger,
		writers: make(map[string]*kafka.Writer),
		closed: false,
	}, nil
}

// Publish отправляет событие в основной топик и при включённом DebugEnabled
// дублирует JSON-представление в debug-топик (best-effort, не ломая основной поток).
func (p *Producer) Publish(ctx context.Context, msg PublishMessage) error {
	if err := p.checkOpen(); err != nil {
		return err
	}

	topic := strings.TrimSpace(msg.Topic)
	if topic == "" {
		return errors.New("kafka producer: topic is required")
	}

	headers := p.buildHeaders(msg.Meta, msg.Headers)

	writer, err := p.getOrCreateWriter(topic)
	if err != nil {
		return err
	}

	kafkaMsg := kafka.Message{
		Key:     msg.Key,
		Value:   msg.Value,
		Headers: headers,
		Time:    time.Now().UTC(),
	}

	if err := writer.WriteMessages(ctx, kafkaMsg); err != nil {
		return fmt.Errorf("publish to topic %s: %w", topic, err)
	}

	if p.cfg.DebugEnabled && p.cfg.DebugTopic != "" && topic != p.cfg.DebugTopic {
		p.publishDebugBestEffort(ctx, topic, msg, headers)
	}

	return nil
}

// PublishDLQ отправляет необработанное сообщение в топик <original_topic>.dlq.
func (p *Producer) PublishDLQ(ctx context.Context, originalTopic string, meta MessageMeta, key []byte, rawPayload []byte, errMsg string, attempts int) error {
	dlqTopic := p.cfg.DLQTopic(originalTopic)
	if dlqTopic == "" {
		return errors.New("kafka producer: cannot resolve DLQ topic")
	}

	envelope := DLQMessage{
		OriginalTopic: originalTopic,
		EventID:       meta.EventID,
		Error:         errMsg,
		Attempts:      attempts,
		RawPayloadB64: rawPayload,
		FailedAt:      time.Now().UTC(),
	}

	encoded, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("marshal dlq message: %w", err)
	}

	dlqMeta := meta
	dlqMeta.OriginTopic = originalTopic
	dlqMeta.ContentType = "application/json"

	return p.Publish(ctx, PublishMessage{
		Topic: dlqTopic,
		Key:   key,
		Value: encoded,
		Meta:  dlqMeta,
	})
}

func (p *Producer) publishDebugBestEffort(ctx context.Context, sourceTopic string, msg PublishMessage, headers []kafka.Header) {
	debugWriter, err := p.getOrCreateWriter(p.cfg.DebugTopic)
	if err != nil {
		p.logger.Warn("kafka debug writer init failed", "topic", p.cfg.DebugTopic, "error", err)
		return
	}

	// Для отладки оборачиваем payload в JSON-конверт: если это уже JSON, оставляем читаемым,
	// если Protobuf — кладём raw bytes/base64, чтобы не потерять данные.
	debugPayload := struct {
		SourceTopic string          `json:"source_topic"`
		EventID     string          `json:"event_id,omitempty"`
		EventType   string          `json:"event_type,omitempty"`
		Key         string          `json:"key,omitempty"`
		PayloadJSON json.RawMessage `json:"payload_json,omitempty"`
		PayloadB64  []byte          `json:"payload_b64,omitempty"`
		LoggedAt    time.Time       `json:"logged_at"`
	}{
		SourceTopic: sourceTopic,
		EventID:     msg.Meta.EventID,
		EventType:   msg.Meta.EventType,
		Key:      string(msg.Key),
		LoggedAt: time.Now().UTC(),
	}

	if json.Valid(msg.Value) {
		debugPayload.PayloadJSON = json.RawMessage(msg.Value)
	} else {
		debugPayload.PayloadB64 = msg.Value
	}

	encoded, err := json.Marshal(debugPayload)
	if err != nil {
		p.logger.Warn("kafka debug payload marshal failed", "error", err)
		return
	}

	debugCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()

	debugHeaders := append([]kafka.Header(nil), headers...)
	debugHeaders = append(debugHeaders, kafka.Header{
		Key:   HeaderOriginTopic,
		Value: []byte(sourceTopic),
	})

	if err := debugWriter.WriteMessages(debugCtx, kafka.Message{
		Key:     msg.Key,
		Value:   encoded,
		Headers: debugHeaders,
		Time:    time.Now().UTC(),
	}); err != nil {
		p.logger.Warn("kafka debug publish failed", "topic", p.cfg.DebugTopic, "error", err)
	}
}

func (p *Producer) buildHeaders(meta MessageMeta, extra []kafka.Header) []kafka.Header {
	base := meta.ToKafkaHeaders()
	if len(extra) == 0 {
		return base
	}
	out := make([]kafka.Header, 0, len(base)+len(extra))
	out = append(out, base...)
	out = append(out, extra...)
	return out
}

func (p *Producer) getOrCreateWriter(topic string) (*kafka.Writer, error) {
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return nil, errors.New("kafka producer is closed")
	}
	if w, ok := p.writers[topic]; ok {
		p.mu.RUnlock()
		return w, nil
	}
	p.mu.RUnlock()

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return nil, errors.New("kafka producer is closed")
	}
	if w, ok := p.writers[topic]; ok {
		return w, nil
	}

	w := &kafka.Writer{
		Addr:         kafka.TCP(p.cfg.Brokers...),
		Topic:        topic,
		Balancer:     &kafka.Hash{}, // детерминированное партиционирование по Key (user_id)
		BatchTimeout: p.cfg.BatchTimeout,
		WriteTimeout: p.cfg.WriteTimeout,
		RequiredAcks: kafka.RequiredAcks(p.cfg.RequiredAcks),
		MaxAttempts:  p.cfg.MaxAttempts,
		Async:        false, // для outbox-relay нужна синхронная гарантия доставки перед отметкой published
	}

	p.writers[topic] = w
	return w, nil
}

func (p *Producer) checkOpen() error {
	p.mu.RLock()
	closed := p.closed
	p.mu.RUnlock()
	if closed {
		return errors.New("kafka producer is closed")
	}
	return nil
}

// Close корректно закрывает все созданные kafka.Writer и сбрасывает буферы.
func (p *Producer) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	writers := make([]*kafka.Writer, 0, len(p.writers))
	for _, w := range p.writers {
		writers = append(writers, w)
	}
	p.writers = make(map[string]*kafka.Writer)
	p.mu.Unlock()

	var firstErr error
	for _, w := range writers {
		if err := w.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

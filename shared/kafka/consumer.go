package kafka

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)

// IncomingMessage представляет прочитанное из Kafka событие вместе с распарсенными метаданными.
type IncomingMessage struct {
	Topic     string
	Partition int
	Offset    int64
	Key       []byte
	Value     []byte
	Headers   []kafka.Header
	Meta      MessageMeta
	Time      time.Time
}

// MessageHandler обрабатывает одно событие.
// Возврат nil означает успех — можно коммитить офсет.
// Возврат ошибки запускает ретраи, а при исчерпании попыток (если включён DLQ) — отправку в *.dlq.
type MessageHandler func(ctx context.Context, msg IncomingMessage) error

// ConsumerConfig задаёт параметры чтения из конкретного топика в рамках consumer group.
type ConsumerConfig struct {
	Topic         string
	GroupID       string
	MinBytes      int
	MaxBytes      int
	MaxWait       time.Duration
	RetryBackoff  time.Duration
	MaxRetries    int // количество повторных попыток сверх первой (0 = без ретраев)
	DLQEnabled    bool
	CommitOnError bool // обычно false: при ошибке в DLQ коммитим после успешной записи в DLQ
}

// Consumer — обертка над kafka.Reader с ручным коммитом и поддержкой DLQ.
// В реальных проектах для сложных пайплайнов часто используют фреймворки/клиенты с явными
// хуками rebalance, метриками lag и разделением transient/permanent ошибок (чтобы не гонять
// битый protobuf в ретраях N раз перед DLQ).
type Consumer struct {
	baseCfg Config
	cfg     ConsumerConfig
	dlqProd *Producer // опционально; нужен только при DLQEnabled=true
	logger  *slog.Logger

	reader *kafka.Reader
	mu     sync.Mutex
	closed bool
}

func NewConsumer(baseCfg Config, cfg ConsumerConfig, dlqProd *Producer, logger *slog.Logger) (*Consumer, error) {
	if len(baseCfg.Brokers) == 0 {
		return nil, errors.New("kafka consumer: brokers list is empty")
	}

	topic := strings.TrimSpace(cfg.Topic)
	if topic == "" {
		return nil, errors.New("kafka consumer: topic is required")
	}

	groupID := strings.TrimSpace(cfg.GroupID)
	if groupID == "" {
		groupID = strings.TrimSpace(baseCfg.GroupID)
	}
	if groupID == "" {
		return nil, errors.New("kafka consumer: group_id is required")
	}

	if logger == nil {
		logger = slog.Default()
	}

	minBytes := cfg.MinBytes
	if minBytes <= 0 {
		minBytes = 1
	}
	maxBytes := cfg.MaxBytes
	if maxBytes <= 0 {
		maxBytes = 10 << 20 // 10 MiB
	}
	maxWait := cfg.MaxWait
	if maxWait <= 0 {
		maxWait = 500 * time.Millisecond
	}
	retryBackoff := cfg.RetryBackoff
	if retryBackoff <= 0 {
		retryBackoff = 250 * time.Millisecond
	}
	maxRetries := cfg.MaxRetries
	if maxRetries < 0 {
		maxRetries = 0
	}

	cfg.Topic = topic
	cfg.GroupID = groupID
	cfg.MinBytes = minBytes
	cfg.MaxBytes = maxBytes
	cfg.MaxWait = maxWait
	cfg.RetryBackoff = retryBackoff
	cfg.MaxRetries = maxRetries

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        baseCfg.Brokers,
		GroupID:        groupID,
		Topic:          topic,
		MinBytes:       minBytes,
		MaxBytes:       maxBytes,
		MaxWait:        maxWait,
		CommitInterval: 0, // 0 = ручной коммит через CommitMessages (защита от потери при падении)
	})

	return &Consumer{
		baseCfg: baseCfg,
		cfg:     cfg,
		dlqProd: dlqProd,
		logger:  logger,
		reader:  reader,
		closed:  false,
	}, nil
}

// Run запускает цикл чтения сообщений до отмены ctx или вызова Close.
func (c *Consumer) Run(ctx context.Context, handler MessageHandler) error {
	if handler == nil {
		return errors.New("kafka consumer: handler is required")
	}

	for {
		// 1) Читаем сообщение (оффсет берется автоматом из comit_offset группы)
		msg, err := c.reader.FetchMessage(ctx)

		// Если не удалось, значит ждем и пытаемся снова
		if err != nil {
			if ctx.Err() != nil || c.isClosed() {
				return nil
			}
			// Временная ошибка чтения/ребаланса: логируем и даём короткую паузу перед следующей попыткой.
			c.logger.Warn("kafka fetch message failed",
				"topic", c.cfg.Topic,
				"group_id", c.cfg.GroupID,
				"error", err,
			)
			if sleepErr := sleepContext(ctx, c.cfg.RetryBackoff); sleepErr != nil {
				return nil
			}
			continue
		}

		// 2) Парсим сообщение
		parsedMeta := MetaFromHeaders(msg.Headers)
		if parsedMeta.EventType == "" {
			parsedMeta.EventType = msg.Topic
		}

		msgCtx := ContextWithMeta(ctx, parsedMeta)
		incoming := IncomingMessage{
			Topic:     msg.Topic,
			Partition: msg.Partition,
			Offset:    msg.Offset,
			Key:       msg.Key,
			Value:     msg.Value,
			Headers:   msg.Headers,
			Meta:      parsedMeta,
			Time:      msg.Time,
		}

		// 3) Вызываем функцию обработки сообщения (по сути атомарно INBOX + бизнес логика)
		attempts, procErr := c.processWithRetry(msgCtx, handler, incoming)
		if procErr != nil {
			c.logger.Error("kafka message processing failed",
				"topic", msg.Topic,
				"partition", msg.Partition,
				"offset", msg.Offset,
				"event_id", parsedMeta.EventID,
				"attempts", attempts,
				"error", procErr,
			)

			if c.cfg.DLQEnabled && c.dlqProd != nil {
				dlqMeta := parsedMeta
				dlqMeta.Attempt = fmt.Sprintf("%d", attempts)
				if dlqErr := c.dlqProd.PublishDLQ(msgCtx, msg.Topic, dlqMeta, msg.Key, msg.Value, procErr.Error(), attempts); dlqErr != nil {
					c.logger.Error("kafka publish to dlq failed, skipping commit",
						"topic", msg.Topic,
						"partition", msg.Partition,
						"offset", msg.Offset,
						"event_id", parsedMeta.EventID,
						"error", dlqErr,
					)
					// Не коммитим офсет, если даже DLQ не принял сообщение — иначе потеряем факт ошибки.
					continue
				}
			} else if !c.cfg.CommitOnError {
				// Без DLQ оставляем сообщение некоммитнутым, чтобы не потерять его молча.
				continue
			}
		}

		// 4) Если все норм (отработал processWithRetry / записали ошибку) -- коммитим оффсет
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			if ctx.Err() != nil || c.isClosed() {
				return nil
			}
			c.logger.Error("kafka commit offset failed",
				"topic", msg.Topic,
				"partition", msg.Partition,
				"offset", msg.Offset,
				"event_id", parsedMeta.EventID,
				"error", err,
			)
		}
	}
}

func (c *Consumer) processWithRetry(ctx context.Context, handler MessageHandler, incoming IncomingMessage) (int, error) {
	maxAttempts := 1 + c.cfg.MaxRetries
	var lastErr error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err := handler(ctx, incoming); err != nil {
			lastErr = err
			if attempt == maxAttempts {
				return attempt, err
			}
			backoff := c.cfg.RetryBackoff * time.Duration(attempt)
			if sleepErr := sleepContext(ctx, backoff); sleepErr != nil {
				return attempt, fmt.Errorf("%w (interrupted during retry backoff: %v)", lastErr, sleepErr)
			}
			continue
		}
		return attempt, nil
	}

	return maxAttempts, lastErr
}

func (c *Consumer) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

// Close останавливает kafka.Reader и освобождает соединения.
func (c *Consumer) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	reader := c.reader
	c.mu.Unlock()

	if reader == nil {
		return nil
	}
	return reader.Close()
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

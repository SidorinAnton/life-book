package kafka

import (
	"fmt"
	"strings"
	"time"

	"github.com/SidorinAnton/life-book/shared/config"
)

// Config описывает параметры подключения к Kafka для продюсеров и консьюмеров.
// В реальных проектах поверх этого часто добавляют TLS/SASL, Schema Registry URL и таймауты
// метаданных — для локального docker-compose оставляем plain-текст и явные дефолты.
type Config struct {
	Brokers       []string
	ClientID      string
	GroupID       string
	DebugTopic    string
	DebugEnabled  bool
	DLQSuffix     string
	DialTimeout   time.Duration
	WriteTimeout  time.Duration
	ReadTimeout   time.Duration
	BatchTimeout  time.Duration
	MaxAttempts   int
	RequiredAcks  int // -1 (all), 1 (leader), 0 (none)
	CommitEnabled bool
}

// LoadConfig читает базовые настройки Kafka из переменных окружения.
// servicePrefix позволяет переопределять отдельные параметры под конкретный сервис (например, USER_SERVICE).
func LoadConfig(servicePrefix string) (Config, error) {
	rawBrokers := config.String("KAFKA_BROKERS", "")
	if rawBrokers == "" {
		rawBrokers = config.String("KAFKA_BOOTSTRAP_SERVERS", "")
	}
	if rawBrokers == "" {
		rawBrokers = config.String("KAFKA_EXTERNAL_BOOTSTRAP_SERVERS", "")
	}
	if rawBrokers == "" {
		return Config{}, fmt.Errorf("missing required env var KAFKA_BROKERS (or KAFKA_BOOTSTRAP_SERVERS)")
	}

	brokers := parseBrokers(rawBrokers)
	if len(brokers) == 0 {
		return Config{}, fmt.Errorf("KAFKA_BROKERS contains no valid addresses")
	}

	prefix := strings.TrimSpace(servicePrefix)
	clientID := config.String("KAFKA_CLIENT_ID", "")
	if clientID == "" && prefix != "" {
		clientID = strings.ToLower(strings.ReplaceAll(prefix, "_", "-"))
	}
	if clientID == "" {
		clientID = "lifebook"
	}

	groupID := ""
	if prefix != "" {
		groupID = config.String(prefix+"_KAFKA_GROUP_ID", "")
	}
	if groupID == "" {
		groupID = config.String("KAFKA_GROUP_ID", "")
	}

	maxAttempts, err := config.Int("KAFKA_MAX_ATTEMPTS", 5)
	if err != nil {
		return Config{}, err
	}
	if maxAttempts < 1 {
		return Config{}, fmt.Errorf("KAFKA_MAX_ATTEMPTS must be >= 1")
	}

	requiredAcks, err := config.Int("KAFKA_REQUIRED_ACKS", -1)
	if err != nil {
		return Config{}, err
	}

	debugTopic := config.String("KAFKA_DEBUG_TOPIC", "debug.events")
	debugEnabled := strings.EqualFold(config.String("KAFKA_DEBUG_ENABLED", "false"), "true")

	dlqSuffix := config.String("KAFKA_DLQ_SUFFIX", ".dlq")
	if !strings.HasPrefix(dlqSuffix, ".") {
		dlqSuffix = "." + dlqSuffix
	}

	return Config{
		Brokers:       brokers,
		ClientID:      clientID,
		GroupID:       groupID,
		DebugTopic:    debugTopic,
		DebugEnabled:  debugEnabled,
		DLQSuffix:     dlqSuffix,
		DialTimeout:   config.Duration("KAFKA_DIAL_TIMEOUT", 5*time.Second),
		WriteTimeout:  config.Duration("KAFKA_WRITE_TIMEOUT", 10*time.Second),
		ReadTimeout:   config.Duration("KAFKA_READ_TIMEOUT", 10*time.Second),
		BatchTimeout:  config.Duration("KAFKA_BATCH_TIMEOUT", 50*time.Millisecond),
		MaxAttempts:   maxAttempts,
		RequiredAcks:  requiredAcks,
		CommitEnabled: true,
	}, nil
}

// DLQTopic формирует имя DLQ-топика
func (c Config) DLQTopic(topic string) string {
	trimmed := strings.TrimSpace(topic)
	if trimmed == "" {
		return ""
	}
	suffix := c.DLQSuffix
	if suffix == "" {
		suffix = ".dlq"
	}
	if strings.HasSuffix(trimmed, suffix) {
		return trimmed
	}
	return trimmed + suffix
}

func parseBrokers(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))

	for _, p := range parts {
		addr := strings.TrimSpace(p)
		if addr == "" {
			continue
		}
		if _, ok := seen[addr]; ok {
			continue
		}
		seen[addr] = struct{}{}
		out = append(out, addr)
	}
	return out
}

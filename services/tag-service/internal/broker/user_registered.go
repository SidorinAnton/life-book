package broker

import (
	"context"
	"fmt"
	"log/slog"

	usereventsv1 "github.com/SidorinAnton/life-book/proto/events/user/v1"
	"github.com/SidorinAnton/life-book/shared/kafka"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

// TopicUserRegistered -- Kafka-топик события "пользователь зарегистрировался".
const TopicUserRegistered = "user.registered"

// UserRegisteredSeeder описывает минимальный контракт сервиса, нужный брокеру.
// В реальных проектах на Go это помогает писать unit-тесты для хендлера без поднятия БД
// и не тянуть весь TagService с его CRUD-методами.
type UserRegisteredSeeder interface {
	SeedSystemTagsForEvent(
		ctx context.Context,
		consumerGroup string,
		eventID string,
		eventType string,
		userID uuid.UUID,
	) (bool, error)
}

// UserRegisteredHandler -- тонкий адаптер Kafka-сообщения user.registered.
// Не знает про pgxpool, pgx.Tx и детали SQL/inbox -- вся атомарность внутри сервиса/UoW.
type UserRegisteredHandler struct {
	seeder        UserRegisteredSeeder
	consumerGroup string
	log           *slog.Logger
}

func NewUserRegisteredHandler(
	seeder UserRegisteredSeeder,
	consumerGroup string,
	log *slog.Logger,
) *UserRegisteredHandler {
	if log == nil {
		log = slog.Default()
	}
	return &UserRegisteredHandler{seeder: seeder, consumerGroup: consumerGroup, log: log}
}

// Handle реализует kafka.consumer.MessageHandler.
// Возврат nil означает успех (Consumer закоммитит офсет), ошибка -- ретрай -> DLQ.
func (h *UserRegisteredHandler) Handle(ctx context.Context, msg kafka.IncomingMessage) error {
	var evt usereventsv1.UserRegistered
	if err := proto.Unmarshal(msg.Value, &evt); err != nil {
		// Битый protobuf -- permanent-ошибка: в продакшене обычно помечают как non-retryable,
		// чтобы сразу отправить в DLQ и не тратить попытки/очередь на ретраях.
		return fmt.Errorf("unmarshal %s: %w", TopicUserRegistered, err)
	}

	userID, err := uuid.Parse(evt.UserId)
	if err != nil || userID == uuid.Nil {
		return fmt.Errorf("invalid user_id %q in %s", evt.UserId, TopicUserRegistered)
	}

	// Источник истины для event_id -- заголовок сообщения (выставляет outbox relay);
	// fallback на payload оставляем на случай ручных/тестовых событий.
	eventID := msg.Meta.EventID
	if eventID == "" {
		eventID = evt.EventId
	}
	if eventID == "" {
		return fmt.Errorf("event_id is empty in both header and payload of %s", TopicUserRegistered)
	}

	eventType := msg.Meta.EventType
	if eventType == "" {
		eventType = TopicUserRegistered
	}

	processed, err := h.seeder.SeedSystemTagsForEvent(ctx, h.consumerGroup, eventID, eventType, userID)
	if err != nil {
		return fmt.Errorf("process %s (event_id=%s user_id=%s): %w", TopicUserRegistered, eventID, userID, err)
	}

	if !processed {
		h.log.Info(TopicUserRegistered+" duplicate skipped",
			"consumer_group", h.consumerGroup,
			"event_id", eventID,
			"user_id", userID.String(),
			"topic", msg.Topic,
			"partition", msg.Partition,
			"offset", msg.Offset,
		)
		return nil
	}

	h.log.Info(TopicUserRegistered+" processed",
		"consumer_group", h.consumerGroup,
		"event_id", eventID,
		"user_id", userID.String(),
		"topic", msg.Topic,
		"partition", msg.Partition,
		"offset", msg.Offset,
	)
	return nil
}

// Проверяем на этапе компиляции, что метод Handle подходит под тип kafka.MessageHandler.
// В реальных проектах так обычно проверяют интерфейсы (var _ MyInterface = (*Impl)(nil)),
// а для func-типов используют присваивание в переменную/константу с нужным типом.
var _ kafka.MessageHandler = (*UserRegisteredHandler)(nil).Handle

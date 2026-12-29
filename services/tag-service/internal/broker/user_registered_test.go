package broker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	usereventsv1 "github.com/SidorinAnton/life-book/proto/events/user/v1"
	"github.com/SidorinAnton/life-book/shared/kafka"
	"github.com/SidorinAnton/life-book/shared/meta"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

type fakeUserRegisteredSeeder struct {
	fn func(ctx context.Context, consumerGroup, eventID, eventType string, userID uuid.UUID) (bool, error)
}

func (f *fakeUserRegisteredSeeder) SeedSystemTagsForEvent(
	ctx context.Context,
	consumerGroup, eventID, eventType string,
	userID uuid.UUID,
) (bool, error) {
	return f.fn(ctx, consumerGroup, eventID, eventType, userID)
}

func TestUserRegisteredHandler_Handle_ValidAndTracingHeaders(t *testing.T) {
	userID := uuid.New()
	eventID := uuid.NewString()
	payload, err := proto.Marshal(&usereventsv1.UserRegistered{
		EventId:   eventID,
		UserId:    userID.String(),
		Email:     "alice@example.com",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	var gotGroupID, gotEventID, gotEventType, gotReqID, gotTraceID string
	var gotUserID uuid.UUID

	// В реальности для тестов адаптера обычно используют сгенерированные моки интерфейса сервиса
	// (mockgen/mockery), чтобы проверять ровно контракт вызова без привязки к БД.
	h := &UserRegisteredHandler{
		seeder: &fakeUserRegisteredSeeder{
			fn: func(ctx context.Context, consumerGroup, eid, etype string, uid uuid.UUID) (bool, error) {
				gotGroupID = consumerGroup
				gotEventID = eid
				gotEventType = etype
				gotUserID = uid
				gotReqID, _ = meta.RequestIDFromContext(ctx)
				gotTraceID, _ = meta.TraceIDFromContext(ctx)
				return true, nil
			},
		},
		consumerGroup: "test-group",
		log:           slog.New(slog.NewTextHandler(io.Discard, nil)),
	}

	msg := kafka.IncomingMessage{
		Topic: TopicUserRegistered,
		Value: payload,
		Meta: kafka.MessageMeta{
			EventID:   eventID,
			EventType: TopicUserRegistered,
			RequestID: "req-123",
			TraceID:   "trace-456",
		},
	}
	ctx := kafka.ContextWithMeta(context.Background(), msg.Meta)

	if err := h.Handle(ctx, msg); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if gotGroupID != "test-group" || gotEventID != eventID || gotEventType != TopicUserRegistered || gotUserID != userID {
		t.Fatalf("unexpected args: eventID=%s eventID=%q type=%q userID=%v", gotGroupID, gotEventID, gotEventType, gotUserID)
	}
	if gotReqID != "req-123" || gotTraceID != "trace-456" {
		t.Fatalf("tracing headers not propagated: req=%q trace=%q", gotReqID, gotTraceID)
	}
}

func TestUserRegisteredHandler_Handle_InvalidPayloadAndUUID(t *testing.T) {
	called := false
	h := &UserRegisteredHandler{
		seeder: &fakeUserRegisteredSeeder{
			fn: func(ctx context.Context, consumerGroup, eventID, eventType string, userID uuid.UUID) (bool, error) {
				called = true
				return false, nil
			},
		},
		consumerGroup: "test-group-2",
		log:           slog.New(slog.NewTextHandler(io.Discard, nil)),
	}

	// Битый protobuf не должен уходить в сервис (иначе consumer будет гонять его по ретраям).
	err := h.Handle(context.Background(), kafka.IncomingMessage{
		Topic: TopicUserRegistered,
		Value: []byte("not-a-proto"),
		Meta:  kafka.MessageMeta{EventID: uuid.NewString()},
	})
	if err == nil || called {
		t.Fatalf("invalid proto: err=%v called=%v", err, called)
	}

	// Невалидный user_id в событии.
	badPayload, _ := proto.Marshal(&usereventsv1.UserRegistered{
		EventId: uuid.NewString(),
		UserId:  "not-a-uuid",
	})
	err = h.Handle(context.Background(), kafka.IncomingMessage{
		Topic: TopicUserRegistered,
		Value: badPayload,
		Meta:  kafka.MessageMeta{EventID: uuid.NewString()},
	})
	if err == nil || called {
		t.Fatalf("invalid user_id: err=%v called=%v", err, called)
	}

	// Проброс ошибки сервиса наверх (для retry/DLQ в consumer).
	wantErr := errors.New("db down")
	h.seeder = &fakeUserRegisteredSeeder{
		fn: func(ctx context.Context, consumerGroup, eventID, eventType string, userID uuid.UUID) (bool, error) {
			return false, wantErr
		},
	}
	goodPayload, _ := proto.Marshal(&usereventsv1.UserRegistered{
		EventId: uuid.NewString(),
		UserId:  uuid.NewString(),
	})
	if err := h.Handle(context.Background(), kafka.IncomingMessage{Value: goodPayload}); !errors.Is(err, wantErr) {
		t.Fatalf("got err %v, want %v", err, wantErr)
	}
}

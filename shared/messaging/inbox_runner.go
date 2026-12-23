package messaging

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// IdempotentRunner оборачивает бизнес-логику консьюмера проверкой через InboxStore.
type IdempotentRunner struct {
	store         InboxStore
	consumerGroup string
	leaseTTL      time.Duration // ...
}

func NewIdempotentRunner(store InboxStore, consumerGroup string, leaseTTL time.Duration) (*IdempotentRunner, error) {
	if store == nil {
		return nil, errors.New("inbox: store is required")
	}
	group := strings.TrimSpace(consumerGroup)
	if group == "" {
		return nil, errors.New("inbox: consumer_group is required")
	}
	if leaseTTL <= 0 {
		leaseTTL = 5 * time.Minute
	}
	return &IdempotentRunner{
		store:         store,
		consumerGroup: group,
		leaseTTL:      leaseTTL,
	}, nil
}

// Run выполняет fn ровно один раз для пары (consumerGroup, eventID).
// Если eventID пустой -- возвращаем явную ошибку: без ключа дедупликации inbox не защитит от дублей.
func (r *IdempotentRunner) Run(ctx context.Context, eventID, eventType string, fn func(ctx context.Context) error) error {
	if fn == nil {
		return errors.New("inbox: handler fn is required")
	}
	id := strings.TrimSpace(eventID)
	if id == "" {
		return errors.New("inbox: event_id is required for idempotent processing")
	}

	leaseUntil := time.Now().UTC().Add(r.leaseTTL)
	claimed, err := r.store.Claim(ctx, r.consumerGroup, id, eventType, leaseUntil)
	if err != nil {
		return fmt.Errorf("inbox claim %s: %w", id, err)
	}
	if !claimed {
		return nil
	}

	if err := fn(ctx); err != nil {
		_ = r.store.MarkFailed(ctx, r.consumerGroup, id, err.Error())
		return err
	}

	if err := r.store.MarkProcessed(ctx, r.consumerGroup, id, time.Now().UTC()); err != nil {
		return fmt.Errorf("inbox mark processed %s: %w", id, err)
	}
	return nil
}

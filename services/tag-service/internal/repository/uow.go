package repository

import (
	"context"

	"github.com/SidorinAnton/life-book/services/tag-service/internal/model"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/messaging"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TagTxStore interface {
	SeedMany(ctx context.Context, items []CreateTagParams) ([]*model.Tag, error)
	DeleteByID(ctx context.Context, userID, tagID uuid.UUID) error
}

// TxScope описывает набор репозиториев tag-service, привязанных к одной транзакции.
// Сервис зависит от этого интерфейса (или его подмножества), а не от pgx.Tx.
type TagTxScope interface {
	Inbox() messaging.InboxTxStore
	Outbox() messaging.OutboxTxStore
	Tags() TagTxStore
}

type tagTxScope struct {
	tx pgx.Tx
}

func (s *tagTxScope) Inbox() messaging.InboxTxStore {
	return messaging.NewInboxTxRepository(s.tx)
}

func (s *tagTxScope) Outbox() messaging.OutboxTxStore {
	return messaging.NewOutboxTxRepository(s.tx)
}

func (s *tagTxScope) Tags() TagTxStore {
	return &TagTxRepository{tx: s.tx}
}

// NewUnitOfWork создаёт транзакционный скоуп для tag-service поверх общего db.UnitOfWork.
// В реальных проектах при росте числа репозиториев scope часто делают ленивым
// (кэшируют инстансы внутри txScope), чтобы не аллоцировать их на каждом вызове.
func NewUnitOfWork(pool *pgxpool.Pool) db.Transactor[TagTxScope] {
	return db.NewUnitOfWork[TagTxScope](pool, func(tx pgx.Tx) TagTxScope {
		return &tagTxScope{tx: tx}
	})
}

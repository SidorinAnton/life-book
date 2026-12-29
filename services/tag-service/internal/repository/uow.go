package repository

import (
	"context"

	"github.com/SidorinAnton/life-book/services/tag-service/internal/model"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/messaging"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TagSeederTxStore interface {
	SeedMany(ctx context.Context, items []CreateTagParams) ([]*model.Tag, error)
}

// TxScope описывает набор репозиториев tag-service, привязанных к одной транзакции.
// Сервис зависит от этого интерфейса (или его подмножества), а не от pgx.Tx.
type TagTxScope interface {
	Inbox() messaging.InboxTxStore
	Tags() TagSeederTxStore
}

type tagTxScope struct {
	tx pgx.Tx
}

func (s *tagTxScope) Inbox() messaging.InboxTxStore {
	return messaging.NewInboxTxRepository(s.tx)
}

func (s *tagTxScope) Tags() TagSeederTxStore {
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

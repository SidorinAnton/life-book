package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Transactor -- общий контракт Unit of Work для сервисного слоя.
// S -- тип скоупа репозиториев конкретного сервиса (например, TxScope в tag-service, user-service ...).
// Сервис зависит только от этого интерфейса и не знает про pgxpool/pgx.Tx.
type Transactor[S any] interface {
	Do(ctx context.Context, fn func(ctx context.Context, scope S) error) error
}

// UnitOfWork реализует Transactor[S] поверх pgxpool.Pool.
// В реальных продакшен-проектах сюда часто добавляют:
//   - опции уровня изоляции (pgx.TxOptions);
//   - метрики длительности транзакций и счётчики rollback/commit;
//   - поддержку вложенных транзакций (savepoints) или передачу tx через ctx.
type UnitOfWork[S any] struct {
	pool    *pgxpool.Pool
	factory func(tx pgx.Tx) S
}

// NewUnitOfWork создаёт UoW для конкретного сервиса.
// factory собирает набор репозиториев сервиса поверх переданной транзакции pgx.Tx.
func NewUnitOfWork[S any](pool *pgxpool.Pool, factory func(tx pgx.Tx) S) *UnitOfWork[S] {
	return &UnitOfWork[S]{pool: pool, factory: factory}
}

// Do открывает транзакцию, создаёт scope репозиториев и выполняет fn.
// Если fn вернула ошибку (или случилась паника) -- транзакция откатывается.
func (u *UnitOfWork[S]) Do(ctx context.Context, fn func(ctx context.Context, scope S) error) error {
	if u.pool == nil {
		return fmt.Errorf("uow: pool is required")
	}
	if u.factory == nil {
		return fmt.Errorf("uow: factory is required")
	}
	if fn == nil {
		return fmt.Errorf("uow: callback fn is required")
	}

	_, err := WithTx(ctx, u.pool, func(tx pgx.Tx) (struct{}, error) {
		return struct{}{}, fn(ctx, u.factory(tx))
	})
	return err
}

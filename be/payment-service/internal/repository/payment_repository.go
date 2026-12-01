package repository

import (
	"context"

	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/database/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PaymentRepository interface {
	Queries() db.Querier
	GetPool() *pgxpool.Pool
	ExecTx(ctx context.Context, fn func(q db.Querier) error) error
}

type paymentRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewPaymentRepository(pool *pgxpool.Pool) PaymentRepository {
	return &paymentRepository{
		pool:    pool,
		queries: db.New(pool),
	}
}

func (r *paymentRepository) Queries() db.Querier {
	return r.queries
}

func (r *paymentRepository) GetPool() *pgxpool.Pool {
	return r.pool
}

func (r *paymentRepository) ExecTx(ctx context.Context, fn func(q db.Querier) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	qtx := r.queries.WithTx(tx)
	if err := fn(qtx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

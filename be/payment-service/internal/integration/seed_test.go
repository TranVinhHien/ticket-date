//go:build integration

package integration

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	seededProviderID         = uuid.MustParse("88888888-8888-8888-8888-888888888881")
	seededInactiveProviderID = uuid.MustParse("88888888-8888-8888-8888-888888888882")
	seededPaymentUserID      = uuid.MustParse("88888888-8888-8888-8888-888888888883")
	seededPaymentOrderID     = uuid.MustParse("88888888-8888-8888-8888-888888888884")
	seededTransactionID      = uuid.MustParse("88888888-8888-8888-8888-888888888885")
)

func seedTestData(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO payment_providers (id, code, name, is_active)
		VALUES
			($1, 'VNPAY_SEED', 'VNPay Seeded', true),
			($2, 'MOMO_INACTIVE', 'MoMo Inactive', false)
		ON CONFLICT (code) DO NOTHING
	`, seededProviderID, seededInactiveProviderID)
	if err != nil {
		return err
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO payment_transactions (
			id, order_id, user_id, provider_id, amount, currency, status, idempotency_key
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (order_id) DO NOTHING
	`, seededTransactionID, seededPaymentOrderID, seededPaymentUserID, seededProviderID, int64(500000), "VND", "NOT_STARTED", "seed-pay-idem-001")
	return err
}

//go:build integration

package integration

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	seededOrderUserID  = uuid.MustParse("77777777-7777-7777-7777-777777777771")
	seededOrderID      = uuid.MustParse("77777777-7777-7777-7777-777777777772")
	seededOrderItemID  = uuid.MustParse("77777777-7777-7777-7777-777777777773")
	seededTicketTypeID = uuid.MustParse("77777777-7777-7777-7777-777777777774")
	seededOrderCode    = "ORD-SEEDED-0001"
)

func seedTestData(ctx context.Context, pool *pgxpool.Pool) error {
	expiresAt := time.Now().UTC().Add(15 * time.Minute)
	_, err := pool.Exec(ctx, `
		INSERT INTO orders (
			id, user_id, order_code, total_amount, currency, status, expires_at, created_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO NOTHING
	`, seededOrderID, seededOrderUserID, seededOrderCode, int64(1000000), "VND", "PENDING", expiresAt, seededOrderUserID)
	if err != nil {
		return err
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO order_items (
			id, order_id, ticket_type_id, ticket_type_name, sku, quantity, unit_price, subtotal, created_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (id) DO NOTHING
	`, seededOrderItemID, seededOrderID, seededTicketTypeID, "Seeded VIP Ticket", "SEED-VIP-01", 2, int64(500000), int64(1000000), seededOrderUserID)
	return err
}

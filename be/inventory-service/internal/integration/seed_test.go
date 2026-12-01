//go:build integration

package integration

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	seededAdminID      = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	seededTicketTypeID = uuid.MustParse("66666666-6666-6666-6666-666666666661")
	seededInventoryID  = uuid.MustParse("66666666-6666-6666-6666-666666666662")
)

func seedTestData(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO ticket_inventories (
			id, ticket_type_id, total_quantity, held_quantity, sold_quantity, created_by
		) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (ticket_type_id) DO NOTHING
	`, seededInventoryID, seededTicketTypeID, 100, 10, 5, seededAdminID)
	return err
}

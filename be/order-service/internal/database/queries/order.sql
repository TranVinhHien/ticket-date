-- name: CreateOrder :one
INSERT INTO orders (
    id,
    user_id,
    order_code,
    total_amount,
    currency,
    status,
    expires_at,
    paid_at,
    created_by,
    idempotency_key,
    created_at,
    updated_by,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW(), $9, NOW()
)
RETURNING *;

-- name: CreateOrderItem :one
INSERT INTO order_items (
    id,
    order_id,
    ticket_type_id,
    ticket_type_name,
    sku,
    quantity,
    unit_price,
    subtotal,
    created_by,
    created_at,
    updated_by,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), $9, NOW()
)
RETURNING *;

-- name: CreateOrderItemsBatch :many
INSERT INTO order_items (
    id,
    order_id,
    ticket_type_id,
    ticket_type_name,
    sku,
    quantity,
    unit_price,
    subtotal,
    created_by,
    created_at,
    updated_by,
    updated_at
)
SELECT
    unnest(@ids::uuid[]),
    @order_id,
    unnest(@ticket_type_ids::uuid[]),
    unnest(@ticket_type_names::text[]),
    unnest(@skus::text[]),
    unnest(@quantities::int[]),
    unnest(@unit_prices::bigint[]),
    unnest(@subtotals::bigint[]),
    @created_by,
    NOW(),
    @created_by,
    NOW()
RETURNING *;

-- name: CreateOutboxEvent :one
INSERT INTO outbox_event (
    aggregate_id,
    event_type,
    payload,
    status,
    created_at
) VALUES (
    $1, $2, $3, $4, NOW()
)
RETURNING *;

-- name: GetOrderByID :one
SELECT * FROM orders
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetOrderByCode :one
SELECT * FROM orders
WHERE order_code = $1 AND deleted_at IS NULL;

-- name: GetOrderItemsByOrderID :many
SELECT * FROM order_items
WHERE order_id = $1 AND deleted_at IS NULL;

-- name: ListOrdersByUserID :many
SELECT * FROM orders
WHERE user_id = $1 AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountOrdersByUserID :one
SELECT COUNT(*) FROM orders
WHERE user_id = $1 AND deleted_at IS NULL;

-- name: GetOrderByIdempotencyKey :one
SELECT * FROM orders
WHERE idempotency_key = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: ListOrdersByStatus :many
SELECT * FROM orders
WHERE status = $1 AND deleted_at IS NULL
ORDER BY created_at ASC
LIMIT $2 OFFSET $3;

-- name: ClaimPendingOutboxEvents :many
WITH cte AS (
    SELECT id FROM outbox_event
    WHERE status = 0
    ORDER BY created_at ASC
    LIMIT $1
    FOR UPDATE SKIP LOCKED
)
UPDATE outbox_event o
SET status = 1, updated_at = NOW()
FROM cte
WHERE o.id = cte.id
RETURNING o.*;

-- name: MarkOutboxEventSuccess :one
UPDATE outbox_event
SET
    status = 2,
    published_at = NOW(),
    last_error = NULL,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: MarkOutboxEventFailed :one
UPDATE outbox_event
SET
    retry_count = retry_count + $2,
    status = 3,
    last_error = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: MarkOutboxEventRetryOrFailed :one
UPDATE outbox_event
SET
    retry_count = retry_count + 1,
    status = CASE WHEN retry_count + 1 >= $2 THEN 3 ELSE 0 END,
    last_error = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: RecoverStaleSendingOutboxEvents :execrows
UPDATE outbox_event
SET
    retry_count = retry_count + 1,
    status = CASE WHEN retry_count + 1 >= $1 THEN 3 ELSE 0 END,
    last_error = 'recovered from stale SENDING state',
    updated_at = NOW()
WHERE status = 1
  AND updated_at <= NOW() - ($2::bigint * INTERVAL '1 second');

-- name: MarkOrderReserved :one
UPDATE orders
SET
    status = 'RESERVED',
    updated_at = NOW()
WHERE id = $1
  AND status = 'PENDING'
  AND deleted_at IS NULL
RETURNING *;

-- name: MarkOrderFailed :one
UPDATE orders
SET
    status = 'FAILED',
    message = $2,
    updated_at = NOW()
WHERE id = $1
  AND status = 'PENDING'
  AND deleted_at IS NULL
RETURNING *;

-- name: MarkOrderPaid :one
UPDATE orders
SET
    status = 'PAID',
    paid_at = $2,
    updated_at = NOW()
WHERE id = $1
  AND status = 'RESERVED'
  AND deleted_at IS NULL
RETURNING *;

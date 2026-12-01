-- name: CreatePaymentTransaction :one
INSERT INTO payment_transactions (
    order_id,
    user_id,
    provider_id,
    amount,
    currency,
    status,
    idempotency_key
) VALUES (
    $1, $2, $3, $4, $5, 'NOT_STARTED', $6
)
RETURNING
    id,
    order_id,
    user_id,
    provider_id,
    amount,
    currency,
    status,
    provider_transaction_id,
    checkout_url,
    idempotency_key,
    created_at,
    updated_at;

-- name: GetPaymentTransactionByID :one
SELECT
    id,
    order_id,
    user_id,
    provider_id,
    amount,
    currency,
    status,
    provider_transaction_id,
    checkout_url,
    idempotency_key,
    created_at,
    updated_at
FROM payment_transactions
WHERE id = $1;

-- name: GetPaymentTransactionByOrderID :one
SELECT
    id,
    order_id,
    user_id,
    provider_id,
    amount,
    currency,
    status,
    provider_transaction_id,
    checkout_url,
    idempotency_key,
    created_at,
    updated_at
FROM payment_transactions
WHERE order_id = $1;

-- name: GetPaymentTransactionByIdempotencyKey :one
SELECT
    id,
    order_id,
    user_id,
    provider_id,
    amount,
    currency,
    status,
    provider_transaction_id,
    checkout_url,
    idempotency_key,
    created_at,
    updated_at
FROM payment_transactions
WHERE idempotency_key = $1;

-- name: ListPaymentTransactionsByUserID :many
SELECT
    id,
    order_id,
    user_id,
    provider_id,
    amount,
    currency,
    status,
    provider_transaction_id,
    checkout_url,
    idempotency_key,
    created_at,
    updated_at
FROM payment_transactions
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountPaymentTransactionsByUserID :one
SELECT COUNT(*)
FROM payment_transactions
WHERE user_id = $1;

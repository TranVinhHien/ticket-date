-- name: CreatePaymentTransaction :one
INSERT INTO payment_transactions (
    order_id,
    user_id,
    provider_id,
    amount,
    currency,
    status,
    payment_code,
    checkout_url,
    provider_transaction_id,
    expired_at,
    idempotency_key
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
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
    payment_code,
    reference_code,
    paid_amount,
    paid_at,
    expired_at,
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

-- name: GetPaymentTransactionByPaymentCode :one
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
    payment_code,
    reference_code,
    paid_amount,
    paid_at,
    expired_at,
    created_at,
    updated_at
FROM payment_transactions
WHERE LOWER(payment_code) = LOWER($1);

-- name: MarkPaymentTransactionSuccessAtomic :one
UPDATE payment_transactions
SET
    status = 'SUCCESS',
    provider_transaction_id = $2,
    reference_code = $3,
    paid_amount = $4,
    paid_at = $5,
    updated_at = NOW()
WHERE LOWER(payment_code) = LOWER($1)
  AND status IN ('NOT_STARTED', 'EXECUTING')
  AND amount = $4
  AND (expired_at IS NULL OR expired_at > NOW())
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
    payment_code,
    reference_code,
    paid_amount,
    paid_at,
    expired_at,
    created_at,
    updated_at;

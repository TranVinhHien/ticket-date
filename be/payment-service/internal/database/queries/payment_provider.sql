-- name: CreatePaymentProvider :one
INSERT INTO payment_providers (
    code,
    name,
    is_active
) VALUES (
    $1, $2, $3
)
RETURNING id, code, name, is_active, created_at, updated_at;

-- name: GetPaymentProviderByID :one
SELECT id, code, name, is_active, created_at, updated_at
FROM payment_providers
WHERE id = $1;

-- name: GetPaymentProviderByCode :one
SELECT id, code, name, is_active, created_at, updated_at
FROM payment_providers
WHERE LOWER(code) = LOWER($1);

-- name: ListPaymentProviders :many
SELECT id, code, name, is_active, created_at, updated_at
FROM payment_providers
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountPaymentProviders :one
SELECT COUNT(*)
FROM payment_providers;

-- name: ListActivePaymentProviders :many
SELECT id, code, name, is_active, created_at, updated_at
FROM payment_providers
WHERE is_active = TRUE
ORDER BY created_at ASC;

-- name: UpdatePaymentProvider :one
UPDATE payment_providers
SET
    code = $2,
    name = $3,
    is_active = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING id, code, name, is_active, created_at, updated_at;

-- name: DeletePaymentProvider :exec
DELETE FROM payment_providers
WHERE id = $1;

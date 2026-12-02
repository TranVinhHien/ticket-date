-- name: InsertWebhookEventIgnoreConflict :one
INSERT INTO payment_webhook_events (
    provider_id,
    provider_event_id,
    event_type,
    payload,
    processing_status
) VALUES (
    $1, $2, $3, $4, 'PENDING'
)
ON CONFLICT (provider_id, provider_event_id) WHERE provider_event_id IS NOT NULL DO NOTHING
RETURNING
    id,
    provider_id,
    payment_transaction_id,
    provider_event_id,
    event_type,
    payload,
    processing_status,
    verdict,
    error_reason,
    received_at,
    processed_at;

-- name: GetWebhookEventByProviderEventID :one
SELECT
    id,
    provider_id,
    payment_transaction_id,
    provider_event_id,
    event_type,
    payload,
    processing_status,
    verdict,
    error_reason,
    received_at,
    processed_at
FROM payment_webhook_events
WHERE provider_id = $1 AND provider_event_id = $2;

-- name: UpdateWebhookEventVerdict :one
UPDATE payment_webhook_events
SET
    payment_transaction_id = $2,
    processing_status = $3,
    verdict = $4,
    error_reason = $5,
    processed_at = NOW()
WHERE id = $1
RETURNING
    id,
    provider_id,
    payment_transaction_id,
    provider_event_id,
    event_type,
    payload,
    processing_status,
    verdict,
    error_reason,
    received_at,
    processed_at;

-- name: GetReconciliationCursor :one
SELECT provider_id, last_since_id, updated_at
FROM reconciliation_cursors
WHERE provider_id = $1;

-- name: UpsertReconciliationCursor :exec
INSERT INTO reconciliation_cursors (provider_id, last_since_id, updated_at)
VALUES ($1, $2, NOW())
ON CONFLICT (provider_id) DO UPDATE
    SET last_since_id = EXCLUDED.last_since_id,
        updated_at = NOW();

-- name: InsertProcessedReconciliationTxIgnoreConflict :execrows
INSERT INTO processed_reconciliation_transactions (provider_id, api_transaction_id)
VALUES ($1, $2)
ON CONFLICT (provider_id, api_transaction_id) DO NOTHING;

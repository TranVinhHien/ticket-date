-- +goose Up
-- +goose StatementBegin
ALTER TABLE payment_transactions
    ADD COLUMN IF NOT EXISTS payment_code VARCHAR(32) UNIQUE,
    ADD COLUMN IF NOT EXISTS reference_code VARCHAR(100),
    ADD COLUMN IF NOT EXISTS paid_amount BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS paid_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS expired_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_payment_transactions_payment_code
    ON payment_transactions(payment_code)
    WHERE payment_code IS NOT NULL;

ALTER TABLE payment_webhook_events
    ADD COLUMN IF NOT EXISTS verdict BOOLEAN,
    ADD COLUMN IF NOT EXISTS error_reason TEXT;

CREATE TABLE IF NOT EXISTS reconciliation_cursors (
    provider_id UUID PRIMARY KEY REFERENCES payment_providers(id),
    last_since_id VARCHAR(255) NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS processed_reconciliation_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_id UUID NOT NULL REFERENCES payment_providers(id),
    api_transaction_id VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_reconciliation_provider_tx UNIQUE (provider_id, api_transaction_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS processed_reconciliation_transactions;
DROP TABLE IF EXISTS reconciliation_cursors;

ALTER TABLE payment_webhook_events
    DROP COLUMN IF EXISTS error_reason,
    DROP COLUMN IF EXISTS verdict;

DROP INDEX IF EXISTS idx_payment_transactions_payment_code;

ALTER TABLE payment_transactions
    DROP COLUMN IF EXISTS expired_at,
    DROP COLUMN IF EXISTS paid_at,
    DROP COLUMN IF EXISTS paid_amount,
    DROP COLUMN IF EXISTS reference_code,
    DROP COLUMN IF EXISTS payment_code;
-- +goose StatementEnd

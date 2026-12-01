-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- =========================================================
-- 1. PAYMENT PROVIDERS
-- =========================================================

CREATE TABLE IF NOT EXISTS payment_providers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


-- =========================================================
-- 2. PAYMENT TRANSACTIONS
-- =========================================================

CREATE TABLE IF NOT EXISTS payment_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    order_id UUID NOT NULL,
    user_id UUID NOT NULL,

    provider_id UUID NOT NULL
        REFERENCES payment_providers(id),

    amount BIGINT NOT NULL CHECK (amount > 0),
    currency CHAR(3) NOT NULL DEFAULT 'VND',

    status VARCHAR(20) NOT NULL DEFAULT 'NOT_STARTED'
        CHECK (status IN (
            'NOT_STARTED',
            'EXECUTING',
            'SUCCESS',
            'FAILED'
        )),

    provider_transaction_id VARCHAR(255),
    checkout_url TEXT,

    idempotency_key VARCHAR(255) NOT NULL UNIQUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_payment_order
        UNIQUE (order_id),

    CONSTRAINT uq_provider_transaction
        UNIQUE (provider_id, provider_transaction_id)
);

-- Retrieve a user's payment history.
CREATE INDEX IF NOT EXISTS idx_payment_transactions_user_created
    ON payment_transactions(user_id, created_at DESC);

-- Retrieve payments by status for background processing.
CREATE INDEX IF NOT EXISTS idx_payment_transactions_status_created
    ON payment_transactions(status, created_at);


-- =========================================================
-- 3. WALLET ACCOUNTS
-- =========================================================

CREATE TABLE IF NOT EXISTS wallet_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'VND',

    available_balance BIGINT NOT NULL DEFAULT 0
        CHECK (available_balance >= 0),

    held_balance BIGINT NOT NULL DEFAULT 0
        CHECK (held_balance >= 0),

    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE'
        CHECK (status IN (
            'ACTIVE',
            'LOCKED',
            'CLOSED'
        )),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_wallet_user_currency
        UNIQUE (user_id, currency)
);


-- =========================================================
-- 4. LEDGER ENTRIES
-- =========================================================

CREATE TABLE IF NOT EXISTS ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Groups entries belonging to the same financial operation.
    entry_group_id UUID NOT NULL DEFAULT gen_random_uuid(),

    account_id UUID NOT NULL
        REFERENCES wallet_accounts(id),

    -- Source type: PAYMENT, ORDER, REFUND, WALLET_TOPUP.
    reference_type VARCHAR(50) NOT NULL,

    -- ID of the source payment, order, or refund.
    reference_id UUID NOT NULL,

    entry_type VARCHAR(10) NOT NULL
        CHECK (entry_type IN ('DEBIT', 'CREDIT')),

    amount BIGINT NOT NULL CHECK (amount > 0),
    currency CHAR(3) NOT NULL DEFAULT 'VND',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Retrieve wallet transaction history.
CREATE INDEX IF NOT EXISTS idx_ledger_entries_account_created
    ON ledger_entries(account_id, created_at DESC);

-- Retrieve all entries associated with a payment, order, or refund.
CREATE INDEX IF NOT EXISTS idx_ledger_entries_reference
    ON ledger_entries(reference_type, reference_id);

-- Retrieve all entries belonging to the same financial operation.
CREATE INDEX IF NOT EXISTS idx_ledger_entries_group
    ON ledger_entries(entry_group_id);


-- =========================================================
-- 5. PAYMENT WEBHOOK EVENTS
-- =========================================================

CREATE TABLE IF NOT EXISTS payment_webhook_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    provider_id UUID NOT NULL
        REFERENCES payment_providers(id),

    payment_transaction_id UUID
        REFERENCES payment_transactions(id),

    provider_event_id VARCHAR(255),
    event_type VARCHAR(100) NOT NULL,

    payload JSONB NOT NULL,

    processing_status VARCHAR(20) NOT NULL DEFAULT 'PENDING'
        CHECK (processing_status IN (
            'PENDING',
            'PROCESSING',
            'PROCESSED',
            'FAILED'
        )),

    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);

-- Prevent duplicate webhook events from the same provider.
CREATE UNIQUE INDEX IF NOT EXISTS uq_payment_webhook_provider_event
    ON payment_webhook_events(provider_id, provider_event_id)
    WHERE provider_event_id IS NOT NULL;

-- Retrieve pending webhook events for background processing.
CREATE INDEX IF NOT EXISTS idx_payment_webhook_pending
    ON payment_webhook_events(received_at)
    WHERE processing_status = 'PENDING';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS payment_webhook_events;
DROP TABLE IF EXISTS ledger_entries;
DROP TABLE IF EXISTS wallet_accounts;
DROP TABLE IF EXISTS payment_transactions;
DROP TABLE IF EXISTS payment_providers;
-- +goose StatementEnd

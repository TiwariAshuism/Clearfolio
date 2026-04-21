-- Ledger domain tables (minimal starter).
--
-- Notes:
-- - This schema is intentionally minimal to unblock implementation.
-- - If you need strict double-entry accounting later, evolve `ledger_entries`
--   into journal/lines with enforced balancing constraints.

CREATE TABLE IF NOT EXISTS ledger_accounts (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    currency TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (user_id, name, currency)
);

CREATE INDEX IF NOT EXISTS idx_ledger_accounts_user_id
    ON ledger_accounts(user_id);

-- NOTE: This is the legacy account-based ledger table. The truth-ledger uses
-- `ledger_entries` (UUID-based) created in later migrations.
CREATE TABLE IF NOT EXISTS ledger_account_entries (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT NOT NULL REFERENCES ledger_accounts(id) ON DELETE CASCADE,
    -- Signed amount; positive=credit, negative=debit (convention).
    amount NUMERIC(36, 18) NOT NULL,
    -- Optional idempotency key for safe retries.
    idempotency_key TEXT,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (account_id, idempotency_key)
);

CREATE INDEX IF NOT EXISTS idx_ledger_account_entries_account_id
    ON ledger_account_entries(account_id);

CREATE INDEX IF NOT EXISTS idx_ledger_account_entries_created_at
    ON ledger_account_entries(created_at);


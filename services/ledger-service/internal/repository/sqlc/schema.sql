-- Source of truth mirrors shared/db/migrations/003_truth_ledger_entries.sql

CREATE TABLE ledger_entries (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    entry_type TEXT NOT NULL,
    asset TEXT NOT NULL,
    amount NUMERIC(36, 18) NOT NULL,
    value_in_inr NUMERIC(36, 18),
    reference_id TEXT NOT NULL,
    group_id TEXT NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    description TEXT,
    category TEXT,
    source TEXT,
    counterparty TEXT,
    metadata JSONB,
    UNIQUE (reference_id, entry_type, asset)
);

CREATE INDEX idx_ledger_entries_user_id_occurred_at
    ON ledger_entries(user_id, occurred_at DESC);

CREATE INDEX idx_ledger_entries_user_id_group_id
    ON ledger_entries(user_id, group_id);

CREATE TABLE ledger_dead_letters (
    id UUID PRIMARY KEY,
    topic TEXT NOT NULL,
    message_key TEXT,
    payload JSONB,
    error TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_ledger_dead_letters_created_at
    ON ledger_dead_letters(created_at DESC);


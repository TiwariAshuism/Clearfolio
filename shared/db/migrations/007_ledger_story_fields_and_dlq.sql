-- Ledger story fields + dead-letter queue for consumer robustness.

ALTER TABLE IF EXISTS ledger_entries
    ADD COLUMN IF NOT EXISTS description TEXT,
    ADD COLUMN IF NOT EXISTS category TEXT,
    ADD COLUMN IF NOT EXISTS source TEXT,
    ADD COLUMN IF NOT EXISTS counterparty TEXT,
    ADD COLUMN IF NOT EXISTS metadata JSONB;

CREATE TABLE IF NOT EXISTS ledger_dead_letters (
    id UUID PRIMARY KEY,
    topic TEXT NOT NULL,
    message_key TEXT,
    payload JSONB,
    error TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ledger_dead_letters_created_at
    ON ledger_dead_letters(created_at DESC);


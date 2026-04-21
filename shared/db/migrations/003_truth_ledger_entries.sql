-- Truth ledger (financial story) tables.
--
-- We rename the earlier minimal tables to avoid breaking history and then
-- create the new truth-layer `ledger_entries` table used by ingestion.

-- Only rename the legacy account-based ledger_entries table if it exists.
-- If the truth-ledger table already exists (UUID-based), do nothing.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_name = 'ledger_entries'
          AND column_name = 'account_id'
    ) AND NOT EXISTS (
        SELECT 1
        FROM information_schema.tables
        WHERE table_name = 'ledger_account_entries'
    ) THEN
        ALTER TABLE ledger_entries RENAME TO ledger_account_entries;
    END IF;
END
$$;

-- New truth-layer entries (UUIDs, grouped per pipeline txn id).
CREATE TABLE IF NOT EXISTS ledger_entries (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    entry_type TEXT NOT NULL, -- 'INFLOW', 'OUTFLOW', 'FEE'
    asset TEXT NOT NULL,      -- 'BTC', 'INR', ...
    amount NUMERIC(36, 18) NOT NULL,
    value_in_inr NUMERIC(36, 18),
    reference_id TEXT NOT NULL, -- pipeline txn id (idempotency)
    group_id TEXT NOT NULL,     -- same for all entries of the txn
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (reference_id, entry_type, asset)
);

CREATE INDEX IF NOT EXISTS idx_ledger_entries_user_id_occurred_at
    ON ledger_entries(user_id, occurred_at DESC);

CREATE INDEX IF NOT EXISTS idx_ledger_entries_user_id_group_id
    ON ledger_entries(user_id, group_id);


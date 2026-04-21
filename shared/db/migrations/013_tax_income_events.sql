-- Tax service: income events (airdrops, staking, mining).
--
-- These events are NOT 115BBH realized-gain rows; they represent receipt-time
-- income (slab-rate bucket) and are reported separately.

CREATE TABLE IF NOT EXISTS tax_income_events (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    event_type TEXT NOT NULL, -- AIRDROP | STAKE_REWARD | MINING_REWARD
    asset TEXT NOT NULL,
    qty NUMERIC(36, 18) NOT NULL,
    fmv_inr_paise BIGINT NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    reference_id TEXT NOT NULL,
    group_id TEXT,
    source TEXT,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (user_id, reference_id, event_type, asset)
);

CREATE INDEX IF NOT EXISTS idx_tax_income_events_user_time
    ON tax_income_events(user_id, occurred_at DESC);


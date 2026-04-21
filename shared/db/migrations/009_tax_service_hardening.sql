-- Tax service hardening: unmatched sells, summary cache, insight rate limits.

-- 1) Store unmatched sells for reporting and investigation.
CREATE TABLE IF NOT EXISTS tax_unmatched_sells (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    asset TEXT NOT NULL,
    sell_entry_id TEXT NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    qty NUMERIC(36, 18) NOT NULL,
    proceeds_paise BIGINT NOT NULL,
    fee_paise BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (user_id, sell_entry_id)
);

CREATE INDEX IF NOT EXISTS idx_tax_unmatched_sells_user_time
    ON tax_unmatched_sells(user_id, occurred_at DESC);

-- 2) Incremental summary cache updates.
-- We already created tax_summary; this just ensures it's present.
CREATE TABLE IF NOT EXISTS tax_summary (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    period_type TEXT NOT NULL,
    period_start DATE NOT NULL,
    total_proceeds_paise BIGINT NOT NULL,
    total_profit_paise BIGINT NOT NULL,
    total_tax_paise BIGINT NOT NULL,
    total_tds_paise BIGINT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (user_id, period_type, period_start)
);

-- 3) Insight state for rate limiting.
CREATE TABLE IF NOT EXISTS tax_insight_state (
    user_id TEXT NOT NULL,
    insight_type TEXT NOT NULL,
    last_sent_at TIMESTAMPTZ NOT NULL,
    day_start DATE NOT NULL,
    sent_count INT NOT NULL,
    PRIMARY KEY (user_id, insight_type)
);


-- Tax service tables: FIFO state + realized gains + summaries + event inbox/outbox + insights.
--
-- This migration is designed for correctness:
-- - Unique constraints prevent double-calculation.
-- - Inbox table provides idempotency for Kafka/event ingestion.
-- - Open lots table supports incremental FIFO without full recomputation.

-- 1) Inbox table for idempotent event processing.
CREATE TABLE IF NOT EXISTS tax_event_inbox (
    id UUID PRIMARY KEY,
    topic TEXT NOT NULL,
    partition INT NOT NULL,
    message_offset BIGINT NOT NULL,
    message_key TEXT,
    payload JSONB NOT NULL,
    received_at TIMESTAMPTZ NOT NULL,
    processed_at TIMESTAMPTZ,
    error TEXT,
    UNIQUE (topic, partition, message_offset)
);

CREATE INDEX IF NOT EXISTS idx_tax_event_inbox_processed_at
    ON tax_event_inbox(processed_at);

-- 2) Outbox table for reliable publishing (optional but enables retries).
CREATE TABLE IF NOT EXISTS tax_event_outbox (
    id UUID PRIMARY KEY,
    topic TEXT NOT NULL,
    message_key TEXT,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    published_at TIMESTAMPTZ,
    publish_attempts INT NOT NULL DEFAULT 0,
    last_error TEXT
);

CREATE INDEX IF NOT EXISTS idx_tax_event_outbox_published_at
    ON tax_event_outbox(published_at);

-- 3) Incremental FIFO open lots per user+asset.
CREATE TABLE IF NOT EXISTS tax_open_lots (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    asset TEXT NOT NULL,
    buy_entry_id TEXT NOT NULL,
    buy_occurred_at TIMESTAMPTZ NOT NULL,
    qty_remaining NUMERIC(36, 18) NOT NULL,
    cost_remaining_paise BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (user_id, buy_entry_id)
);

CREATE INDEX IF NOT EXISTS idx_tax_open_lots_user_asset_time
    ON tax_open_lots(user_id, asset, buy_occurred_at);

-- 4) Realized matches (FIFO output) per sell ↔ buy.
CREATE TABLE IF NOT EXISTS realized_gains (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    asset TEXT NOT NULL,
    sell_entry_id TEXT NOT NULL,
    buy_entry_id TEXT NOT NULL,
    matched_qty NUMERIC(36, 18) NOT NULL,
    proceeds_paise BIGINT NOT NULL,
    cost_paise BIGINT NOT NULL,
    fee_paise BIGINT NOT NULL,
    profit_paise BIGINT NOT NULL,
    sell_occurred_at TIMESTAMPTZ NOT NULL,
    buy_occurred_at TIMESTAMPTZ NOT NULL,
    tax_paise BIGINT NOT NULL,
    tds_paise BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (user_id, sell_entry_id, buy_entry_id)
);

CREATE INDEX IF NOT EXISTS idx_realized_gains_user_sell_time
    ON realized_gains(user_id, sell_occurred_at DESC);

CREATE INDEX IF NOT EXISTS idx_realized_gains_user_asset_sell_time
    ON realized_gains(user_id, asset, sell_occurred_at DESC);

-- 5) Aggregated summaries (denormalized cache; APIs can also compute from realized_gains).
CREATE TABLE IF NOT EXISTS tax_summary (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    period_type TEXT NOT NULL, -- 'MONTH' or 'YEAR'
    period_start DATE NOT NULL, -- month start or year start (UTC)
    total_proceeds_paise BIGINT NOT NULL,
    total_profit_paise BIGINT NOT NULL,
    total_tax_paise BIGINT NOT NULL,
    total_tds_paise BIGINT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (user_id, period_type, period_start)
);

CREATE INDEX IF NOT EXISTS idx_tax_summary_user_period
    ON tax_summary(user_id, period_type, period_start);

-- 6) Insights (dedupe + basic rate limiting).
CREATE TABLE IF NOT EXISTS tax_insights (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    insight_key TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (user_id, insight_key)
);

CREATE INDEX IF NOT EXISTS idx_tax_insights_user_created_at
    ON tax_insights(user_id, created_at DESC);


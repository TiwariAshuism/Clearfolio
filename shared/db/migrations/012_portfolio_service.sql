-- Portfolio service tables: holdings + snapshots + inbox/outbox.

-- 1) Inbox table for idempotent event processing.
CREATE TABLE IF NOT EXISTS portfolio_event_inbox (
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

CREATE INDEX IF NOT EXISTS idx_portfolio_event_inbox_processed_at
    ON portfolio_event_inbox(processed_at);

-- 2) Outbox table for reliable publishing.
CREATE TABLE IF NOT EXISTS portfolio_event_outbox (
    id UUID PRIMARY KEY,
    topic TEXT NOT NULL,
    message_key TEXT,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    published_at TIMESTAMPTZ,
    publish_attempts INT NOT NULL DEFAULT 0,
    last_error TEXT
);

CREATE INDEX IF NOT EXISTS idx_portfolio_event_outbox_published_at
    ON portfolio_event_outbox(published_at);

-- 3) Current holdings per user+asset with average cost (INR paise) per unit.
--
-- avg_cost_paise_per_unit is stored as NUMERIC to avoid rounding drift.
-- total_cost_basis_paise lets us adjust avg cost deterministically on partial sells.
CREATE TABLE IF NOT EXISTS portfolio_holdings (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    asset TEXT NOT NULL,
    quantity NUMERIC(36, 18) NOT NULL,
    total_cost_basis_paise BIGINT NOT NULL,
    avg_cost_paise_per_unit NUMERIC(36, 18) NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (user_id, asset)
);

CREATE INDEX IF NOT EXISTS idx_portfolio_holdings_user_updated
    ON portfolio_holdings(user_id, updated_at DESC);

-- 4) Snapshots for historical portfolio value charts.
CREATE TABLE IF NOT EXISTS portfolio_snapshots (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    total_value_paise BIGINT NOT NULL,
    total_invested_paise BIGINT NOT NULL,
    total_unrealized_pnl_paise BIGINT NOT NULL,
    prices JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_portfolio_snapshots_user_created_at
    ON portfolio_snapshots(user_id, created_at DESC);


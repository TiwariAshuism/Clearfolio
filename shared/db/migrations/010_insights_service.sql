-- Insights service tables: insights + inbox/outbox + per-rule rate limiting.

-- 1) Inbox table for idempotent event processing (Kafka topic/partition/offset).
CREATE TABLE IF NOT EXISTS insights_event_inbox (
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

CREATE INDEX IF NOT EXISTS idx_insights_event_inbox_processed_at
    ON insights_event_inbox(processed_at);

-- 2) Outbox table for reliable publishing (optional but enables retries).
CREATE TABLE IF NOT EXISTS insights_event_outbox (
    id UUID PRIMARY KEY,
    topic TEXT NOT NULL,
    message_key TEXT,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    published_at TIMESTAMPTZ,
    publish_attempts INT NOT NULL DEFAULT 0,
    last_error TEXT
);

CREATE INDEX IF NOT EXISTS idx_insights_event_outbox_published_at
    ON insights_event_outbox(published_at);

-- 3) Core insights table (product-facing).
CREATE TABLE IF NOT EXISTS insights (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    type TEXT NOT NULL,         -- fee_alert, tax_alert, behavior_alert, engagement, ...
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    severity TEXT NOT NULL,     -- low, medium, high
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ,
    is_read BOOLEAN NOT NULL DEFAULT false,
    dedup_key TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_insights_user_created_at
    ON insights(user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_insights_user_type_created_at
    ON insights(user_id, type, created_at DESC);

-- Enforce dedupe: one insight per dedup_key within a time window is implemented
-- at application level (24h cooldown). We still keep a uniqueness guard to
-- prevent accidental exact duplicates.
CREATE UNIQUE INDEX IF NOT EXISTS uidx_insights_user_dedup_key_created_at
    ON insights(user_id, dedup_key, created_at);

-- 4) Per-rule state for rate limiting (min interval + max per day).
CREATE TABLE IF NOT EXISTS insight_state (
    user_id TEXT NOT NULL,
    rule_key TEXT NOT NULL,
    last_sent_at TIMESTAMPTZ NOT NULL,
    day_start DATE NOT NULL,
    sent_count INT NOT NULL,
    PRIMARY KEY (user_id, rule_key)
);


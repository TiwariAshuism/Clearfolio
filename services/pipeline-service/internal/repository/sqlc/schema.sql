-- Source of truth mirrors shared/db/migrations/004_pipeline_outbox.sql

CREATE TABLE pipeline_processed_transactions (
    reference_id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    source TEXT NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL,
    payload_hash TEXT NOT NULL
);

CREATE TABLE pipeline_outbox (
    id UUID PRIMARY KEY,
    topic TEXT NOT NULL,
    message_key TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    published_at TIMESTAMPTZ,
    publish_attempts INT NOT NULL DEFAULT 0,
    last_error TEXT
);

CREATE INDEX idx_pipeline_outbox_unpublished
    ON pipeline_outbox (published_at)
    WHERE published_at IS NULL;

CREATE TABLE pipeline_failures (
    id UUID PRIMARY KEY,
    reference_id TEXT,
    user_id TEXT,
    source TEXT NOT NULL,
    stage TEXT NOT NULL,
    error TEXT NOT NULL,
    payload JSONB,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_pipeline_failures_created_at
    ON pipeline_failures(created_at DESC);


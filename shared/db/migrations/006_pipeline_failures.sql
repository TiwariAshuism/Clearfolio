-- Durable failure storage for pipeline-service.

CREATE TABLE IF NOT EXISTS pipeline_failures (
    id UUID PRIMARY KEY,
    reference_id TEXT,
    user_id TEXT,
    source TEXT NOT NULL,
    stage TEXT NOT NULL,
    error TEXT NOT NULL,
    payload JSONB,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_pipeline_failures_created_at
    ON pipeline_failures(created_at DESC);


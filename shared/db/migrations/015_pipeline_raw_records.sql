-- Pipeline service: immutable raw ingestion records for audit/replay.

CREATE TABLE IF NOT EXISTS pipeline_raw_records (
    id UUID PRIMARY KEY,
    reference_id TEXT NOT NULL,
    user_id TEXT,
    source TEXT NOT NULL,
    payload JSONB NOT NULL,
    received_at TIMESTAMPTZ NOT NULL,
    UNIQUE (reference_id, source)
);

CREATE INDEX IF NOT EXISTS idx_pipeline_raw_records_received_at
    ON pipeline_raw_records(received_at DESC);


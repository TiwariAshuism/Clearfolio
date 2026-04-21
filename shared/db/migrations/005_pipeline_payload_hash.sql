-- Add payload hash for conflict detection (same reference_id, different payload).

ALTER TABLE IF EXISTS pipeline_processed_transactions
    ADD COLUMN IF NOT EXISTS payload_hash TEXT NOT NULL DEFAULT '';


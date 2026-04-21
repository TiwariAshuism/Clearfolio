-- Notification service hardening:
-- - Rename reserved inbox column to message_offset.
-- - Add outbox for produced events.
-- - Add scheduler table for delayed sends/coalescing.

-- 1) Inbox column rename (Postgres allows RENAME COLUMN).
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_name = 'notification_inbox'
          AND column_name = 'offset'
    ) AND NOT EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_name = 'notification_inbox'
          AND column_name = 'message_offset'
    ) THEN
        ALTER TABLE notification_inbox RENAME COLUMN "offset" TO message_offset;
    END IF;
END
$$;

-- Ensure primary key uses message_offset if it was recreated elsewhere.
-- (If the old PK still exists, keep it; application uses message_offset).

-- 2) Outbox for notification.* events.
CREATE TABLE IF NOT EXISTS notification_event_outbox (
    id UUID PRIMARY KEY,
    topic TEXT NOT NULL,
    message_key TEXT,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    published_at TIMESTAMPTZ,
    publish_attempts INT NOT NULL DEFAULT 0,
    last_error TEXT
);

CREATE INDEX IF NOT EXISTS idx_notification_event_outbox_unpublished
    ON notification_event_outbox(published_at, created_at);

-- 3) Scheduler table.
CREATE TABLE IF NOT EXISTS notification_schedule (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    dedup_key TEXT,
    type TEXT NOT NULL,
    payload JSONB NOT NULL,
    send_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'queued', -- queued, sent, cancelled, failed
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_notification_schedule_due
    ON notification_schedule(status, send_at);


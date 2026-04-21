-- name: ProcessedExists :one
SELECT EXISTS(
    SELECT 1
    FROM pipeline_processed_transactions
    WHERE reference_id = $1
) AS exists;

-- name: GetProcessedPayloadHash :one
SELECT payload_hash
FROM pipeline_processed_transactions
WHERE reference_id = $1
LIMIT 1;

-- name: MarkProcessed :exec
INSERT INTO pipeline_processed_transactions (reference_id, user_id, source, processed_at, payload_hash)
VALUES ($1, $2, $3, $4, $5);

-- name: AddOutbox :exec
INSERT INTO pipeline_outbox (
    id, topic, message_key, payload, created_at, published_at, publish_attempts, last_error
)
VALUES ($1, $2, $3, $4, $5, NULL, 0, NULL);

-- name: ListPendingOutbox :many
SELECT id, topic, message_key, payload, created_at, published_at, publish_attempts, last_error
FROM pipeline_outbox
WHERE published_at IS NULL
ORDER BY created_at ASC
LIMIT $1;

-- name: MarkOutboxPublished :exec
UPDATE pipeline_outbox
SET published_at = $1,
    publish_attempts = publish_attempts + 1,
    last_error = NULL
WHERE id = $2;

-- name: MarkOutboxFailed :exec
UPDATE pipeline_outbox
SET publish_attempts = publish_attempts + 1,
    last_error = $1
WHERE id = $2;

-- name: AddFailure :exec
INSERT INTO pipeline_failures (
    id, reference_id, user_id, source, stage, error, payload, created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);


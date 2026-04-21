-- name: CreateLedgerEntry :one
INSERT INTO ledger_entries (
    id, user_id, entry_type, asset, amount, value_in_inr,
    reference_id, group_id, occurred_at, created_at,
    description, category, source, counterparty, metadata
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
RETURNING
    id, user_id, entry_type, asset, amount, value_in_inr,
    reference_id, group_id, occurred_at, created_at,
    description, category, source, counterparty, metadata;

-- name: LedgerEntryExistsByReference :one
SELECT EXISTS(
    SELECT 1
    FROM ledger_entries
    WHERE reference_id = $1
) AS exists;

-- name: ListLedgerEntriesByUserID :many
SELECT
    id, user_id, entry_type, asset, amount, value_in_inr,
    reference_id, group_id, occurred_at, created_at,
    description, category, source, counterparty, metadata
FROM ledger_entries
WHERE user_id = $1
ORDER BY occurred_at DESC, id ASC;

-- name: ListLedgerEntriesByUserIDAndRange :many
SELECT
    id, user_id, entry_type, asset, amount, value_in_inr,
    reference_id, group_id, occurred_at, created_at,
    description, category, source, counterparty, metadata
FROM ledger_entries
WHERE user_id = $1
  AND occurred_at >= $2
  AND occurred_at < $3
ORDER BY occurred_at DESC, id ASC;

-- name: GetCashflowByUserID :one
SELECT
    COALESCE(SUM(CASE WHEN entry_type = 'INFLOW' THEN value_in_inr ELSE 0 END), 0)::NUMERIC(36, 18) AS inflow_in_inr,
    COALESCE(SUM(CASE WHEN entry_type = 'OUTFLOW' THEN value_in_inr ELSE 0 END), 0)::NUMERIC(36, 18) AS outflow_in_inr,
    COALESCE(SUM(CASE WHEN entry_type = 'FEE' THEN value_in_inr ELSE 0 END), 0)::NUMERIC(36, 18) AS fee_in_inr
FROM ledger_entries
WHERE user_id = $1;

-- name: GetCashflowByUserIDAndRange :one
SELECT
    COALESCE(SUM(CASE WHEN entry_type = 'INFLOW' THEN value_in_inr ELSE 0 END), 0)::NUMERIC(36, 18) AS inflow_in_inr,
    COALESCE(SUM(CASE WHEN entry_type = 'OUTFLOW' THEN value_in_inr ELSE 0 END), 0)::NUMERIC(36, 18) AS outflow_in_inr,
    COALESCE(SUM(CASE WHEN entry_type = 'FEE' THEN value_in_inr ELSE 0 END), 0)::NUMERIC(36, 18) AS fee_in_inr
FROM ledger_entries
WHERE user_id = $1
  AND occurred_at >= $2
  AND occurred_at < $3;

-- name: GetDailySummaryByUserIDAndDay :one
SELECT
    COALESCE(SUM(CASE WHEN entry_type = 'INFLOW' THEN value_in_inr ELSE 0 END), 0)::NUMERIC(36, 18) AS inflow_in_inr,
    COALESCE(SUM(CASE WHEN entry_type = 'OUTFLOW' THEN value_in_inr ELSE 0 END), 0)::NUMERIC(36, 18) AS outflow_in_inr,
    COALESCE(SUM(CASE WHEN entry_type = 'FEE' THEN value_in_inr ELSE 0 END), 0)::NUMERIC(36, 18) AS fee_in_inr
FROM ledger_entries
WHERE user_id = $1
  AND occurred_at >= $2
  AND occurred_at < $3;

-- name: AddLedgerDeadLetter :exec
INSERT INTO ledger_dead_letters (id, topic, message_key, payload, error, created_at)
VALUES ($1, $2, $3, $4, $5, $6);


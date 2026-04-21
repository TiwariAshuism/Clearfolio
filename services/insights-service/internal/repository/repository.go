package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Repository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.Begin(ctx)
}

// InboxTryInsert inserts an inbox row; returns false if already exists.
func (r *Repository) InboxTryInsert(
	ctx context.Context,
	tx pgx.Tx,
	topic string,
	partition int,
	offset int64,
	messageKey *string,
	payload []byte,
) (bool, error) {
	id := uuid.New()
	now := time.Now().UTC()

	var mk interface{} = nil
	if messageKey != nil && *messageKey != "" {
		mk = *messageKey
	}

	ct, err := tx.Exec(ctx, `
		INSERT INTO insights_event_inbox (
			id, topic, partition, message_offset, message_key, payload, received_at
		) VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7)
		ON CONFLICT (topic, partition, message_offset) DO NOTHING
	`, id, topic, partition, offset, mk, payload, now)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() == 1, nil
}

func (r *Repository) InboxMarkProcessed(
	ctx context.Context,
	tx pgx.Tx,
	topic string,
	partition int,
	offset int64,
) error {
	_, err := tx.Exec(ctx, `
		UPDATE insights_event_inbox
		SET processed_at = $4, error = NULL
		WHERE topic = $1 AND partition = $2 AND message_offset = $3
	`, topic, partition, offset, time.Now().UTC())
	return err
}

func (r *Repository) InboxMarkFailed(
	ctx context.Context,
	tx pgx.Tx,
	topic string,
	partition int,
	offset int64,
	errMsg string,
) error {
	_, err := tx.Exec(ctx, `
		UPDATE insights_event_inbox
		SET processed_at = $4, error = $5
		WHERE topic = $1 AND partition = $2 AND message_offset = $3
	`, topic, partition, offset, time.Now().UTC(), errMsg)
	return err
}

type InsightInsert struct {
	UserID      string
	Type        string
	Title       string
	Description string
	Severity    model.Severity
	Metadata    json.RawMessage
	CreatedAt   time.Time
	ExpiresAt   *time.Time
	DedupKey    string
}

// InsertInsight stores an insight.
func (r *Repository) InsertInsight(ctx context.Context, tx pgx.Tx, in InsightInsert) (uuid.UUID, error) {
	now := time.Now().UTC()
	id := uuid.New()

	created := in.CreatedAt
	if created.IsZero() {
		created = now
	}

	meta := in.Metadata
	if len(meta) == 0 {
		meta = json.RawMessage(`{}`)
	}

	_, err := tx.Exec(ctx, `
		INSERT INTO insights (
			id, user_id, type, title, description, severity,
			metadata, created_at, expires_at, is_read, dedup_key
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7::jsonb, $8, $9, false, $10
		)
	`, id, in.UserID, in.Type, in.Title, in.Description, string(in.Severity),
		meta, created.UTC(), in.ExpiresAt, in.DedupKey)
	if err != nil {
		return uuid.UUID{}, err
	}

	return id, nil
}

func (r *Repository) MarkInsightRead(ctx context.Context, userID string, id uuid.UUID) error {
	ct, err := r.pool.Exec(ctx, `
		UPDATE insights
		SET is_read = true
		WHERE user_id = $1 AND id = $2
	`, userID, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}

type ListInsightsFilter struct {
	UserID string
	Type   *string
	Limit  int
}

func (r *Repository) ListInsights(ctx context.Context, f ListInsightsFilter) ([]model.Insight, error) {
	if f.Limit <= 0 || f.Limit > 500 {
		f.Limit = 50
	}

	var args []any
	args = append(args, f.UserID)

	where := `WHERE user_id = $1 AND (expires_at IS NULL OR expires_at > now())`
	if f.Type != nil && *f.Type != "" {
		args = append(args, *f.Type)
		where += fmt.Sprintf(" AND type = $%d", len(args))
	}

	args = append(args, f.Limit)
	limitIdx := len(args)

	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT id, user_id, type, title, description, severity,
		       metadata::text, created_at, expires_at, is_read, dedup_key
		FROM insights
		%s
		ORDER BY
		  CASE severity
		    WHEN 'high' THEN 3
		    WHEN 'medium' THEN 2
		    ELSE 1
		  END DESC,
		  created_at DESC
		LIMIT $%d
	`, where, limitIdx), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Insight
	for rows.Next() {
		var in model.Insight
		var sev string
		var metaText string
		if err := rows.Scan(
			&in.ID,
			&in.UserID,
			&in.Type,
			&in.Title,
			&in.Description,
			&sev,
			&metaText,
			&in.CreatedAt,
			&in.ExpiresAt,
			&in.IsRead,
			&in.DedupKey,
		); err != nil {
			return nil, err
		}
		in.Severity = model.Severity(sev)
		in.Metadata = json.RawMessage(metaText)
		in.CreatedAt = in.CreatedAt.UTC()
		if in.ExpiresAt != nil {
			t := in.ExpiresAt.UTC()
			in.ExpiresAt = &t
		}
		out = append(out, in)
	}
	return out, rows.Err()
}

// DedupExistsWithin checks if a dedup key already exists within window.
func (r *Repository) DedupExistsWithin(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
	dedupKey string,
	window time.Duration,
) (bool, error) {
	if window <= 0 {
		window = 24 * time.Hour
	}
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM insights
			WHERE user_id = $1
			  AND dedup_key = $2
			  AND created_at >= (now() - $3::interval)
		)
	`, userID, dedupKey, window.String()).Scan(&exists)
	return exists, err
}

func (r *Repository) CountInsightsToday(ctx context.Context, tx pgx.Tx, userID string) (int, error) {
	var c int
	err := tx.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM insights
		WHERE user_id = $1
		  AND created_at >= date_trunc('day', now())
	`, userID).Scan(&c)
	return c, err
}

// TryRuleRateLimit enforces min interval and max per day for a given rule key.
func (r *Repository) TryRuleRateLimit(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
	ruleKey string,
	minInterval time.Duration,
	maxPerDay int,
) (bool, error) {
	if minInterval <= 0 {
		minInterval = 24 * time.Hour
	}
	if maxPerDay <= 0 {
		maxPerDay = 1
	}

	now := time.Now().UTC()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	var allowed bool
	err := tx.QueryRow(ctx, `
		INSERT INTO insight_state (user_id, rule_key, last_sent_at, day_start, sent_count)
		VALUES ($1, $2, $3, $4::date, 1)
		ON CONFLICT (user_id, rule_key)
		DO UPDATE SET
			last_sent_at = CASE
				WHEN insight_state.day_start <> EXCLUDED.day_start THEN EXCLUDED.last_sent_at
				WHEN (EXCLUDED.last_sent_at - insight_state.last_sent_at) >= ($5::interval)
				     AND insight_state.sent_count < $6
				THEN EXCLUDED.last_sent_at
				ELSE insight_state.last_sent_at
			END,
			day_start = CASE
				WHEN insight_state.day_start <> EXCLUDED.day_start THEN EXCLUDED.day_start
				ELSE insight_state.day_start
			END,
			sent_count = CASE
				WHEN insight_state.day_start <> EXCLUDED.day_start THEN 1
				WHEN (EXCLUDED.last_sent_at - insight_state.last_sent_at) >= ($5::interval)
				     AND insight_state.sent_count < $6
				THEN insight_state.sent_count + 1
				ELSE insight_state.sent_count
			END
		RETURNING
			CASE
				WHEN day_start = EXCLUDED.day_start
				     AND sent_count <= $6
				     AND (EXCLUDED.last_sent_at - last_sent_at) >= ($5::interval)
				THEN true
				WHEN day_start <> EXCLUDED.day_start THEN true
				ELSE false
			END
	`, userID, ruleKey, now, dayStart, minInterval.String(), maxPerDay).Scan(&allowed)
	if err != nil {
		return false, err
	}
	return allowed, nil
}

type WeeklyFeesRow struct {
	FeesPaise int64
}

func (r *Repository) WeeklyFees(ctx context.Context, tx pgx.Tx, userID string) (int64, error) {
	var fees int64
	err := tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(COALESCE(value_in_inr, 0) * 100), 0)::bigint
		FROM ledger_entries
		WHERE user_id = $1
		  AND entry_type = 'FEE'
		  AND occurred_at >= (now() - interval '7 days')
	`, userID).Scan(&fees)
	return fees, err
}

func (r *Repository) TradesToday(ctx context.Context, tx pgx.Tx, userID string) (int64, error) {
	var c int64
	err := tx.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM ledger_entries
		WHERE user_id = $1
		  AND entry_type IN ('INFLOW', 'OUTFLOW')
		  AND asset <> 'INR'
		  AND occurred_at >= date_trunc('day', now())
	`, userID).Scan(&c)
	return c, err
}

func (r *Repository) NightTradesRatioLast7Days(ctx context.Context, tx pgx.Tx, userID string) (float64, int64, error) {
	var night int64
	var total int64
	err := tx.QueryRow(ctx, `
		WITH trades AS (
			SELECT occurred_at AT TIME ZONE 'UTC' AS t
			FROM ledger_entries
			WHERE user_id = $1
			  AND entry_type IN ('INFLOW', 'OUTFLOW')
			  AND asset <> 'INR'
			  AND occurred_at >= (now() - interval '7 days')
		)
		SELECT
			COALESCE(SUM(CASE WHEN EXTRACT(HOUR FROM t) >= 0 AND EXTRACT(HOUR FROM t) < 5 THEN 1 ELSE 0 END), 0)::bigint AS night,
			COALESCE(COUNT(*), 0)::bigint AS total
		FROM trades
	`, userID).Scan(&night, &total)
	if err != nil {
		return 0, 0, err
	}
	if total == 0 {
		return 0, 0, nil
	}
	return float64(night) / float64(total), total, nil
}

func (r *Repository) FirstTradeAt(ctx context.Context, tx pgx.Tx, userID string) (*time.Time, error) {
	var t time.Time
	err := tx.QueryRow(ctx, `
		SELECT occurred_at
		FROM ledger_entries
		WHERE user_id = $1
		  AND entry_type IN ('INFLOW', 'OUTFLOW')
		  AND asset <> 'INR'
		ORDER BY occurred_at ASC
		LIMIT 1
	`, userID).Scan(&t)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	tt := t.UTC()
	return &tt, nil
}

func (r *Repository) TaxTodayPaise(ctx context.Context, tx pgx.Tx, userID string) (int64, error) {
	var tax int64
	err := tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(tax_paise), 0)::bigint
		FROM realized_gains
		WHERE user_id = $1
		  AND sell_occurred_at >= date_trunc('day', now())
	`, userID).Scan(&tax)
	return tax, err
}

func (r *Repository) TaxThisMonthPaise(ctx context.Context, tx pgx.Tx, userID string) (int64, error) {
	var tax int64
	err := tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(tax_paise), 0)::bigint
		FROM realized_gains
		WHERE user_id = $1
		  AND sell_occurred_at >= date_trunc('month', now())
	`, userID).Scan(&tax)
	return tax, err
}

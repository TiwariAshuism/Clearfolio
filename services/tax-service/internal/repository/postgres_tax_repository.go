package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotEnoughHoldings = errors.New("not enough holdings")

type TaxRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresTaxRepository(pool *pgxpool.Pool) *TaxRepository {
	return &TaxRepository{pool: pool}
}

// SumFYProceedsBefore returns the sum of sell proceeds (INR paise) for a user
// within the financial year containing sellTime, strictly before (sellTime,
// sellEntryID) ordering.
//
// It includes proceeds from both realized matches and unmatched sells, since
// 194S thresholds are based on total consideration.
func (r *TaxRepository) SumFYProceedsBefore(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
	fyStart time.Time,
	sellTime time.Time,
	sellEntryID string,
) (int64, error) {
	var realized int64
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(proceeds_paise), 0)::bigint
		FROM realized_gains
		WHERE user_id = $1
		  AND sell_occurred_at >= $2
		  AND (
		        sell_occurred_at < $3
		        OR (sell_occurred_at = $3 AND sell_entry_id < $4)
		  )
	`, userID, fyStart.UTC(), sellTime.UTC(), sellEntryID).Scan(&realized); err != nil {
		return 0, err
	}

	var unmatched int64
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(proceeds_paise), 0)::bigint
		FROM tax_unmatched_sells
		WHERE user_id = $1
		  AND occurred_at >= $2
		  AND (
		        occurred_at < $3
		        OR (occurred_at = $3 AND sell_entry_id < $4)
		  )
	`, userID, fyStart.UTC(), sellTime.UTC(), sellEntryID).Scan(&unmatched); err != nil {
		return 0, err
	}

	return realized + unmatched, nil
}

// SumFYProceedsBeforeNoTx is the non-transactional variant of SumFYProceedsBefore.
func (r *TaxRepository) SumFYProceedsBeforeNoTx(
	ctx context.Context,
	userID string,
	fyStart time.Time,
	sellTime time.Time,
) (int64, error) {
	var realized int64
	if err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(proceeds_paise), 0)::bigint
		FROM realized_gains
		WHERE user_id = $1
		  AND sell_occurred_at >= $2
		  AND sell_occurred_at < $3
	`, userID, fyStart.UTC(), sellTime.UTC()).Scan(&realized); err != nil {
		return 0, err
	}

	var unmatched int64
	if err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(proceeds_paise), 0)::bigint
		FROM tax_unmatched_sells
		WHERE user_id = $1
		  AND occurred_at >= $2
		  AND occurred_at < $3
	`, userID, fyStart.UTC(), sellTime.UTC()).Scan(&unmatched); err != nil {
		return 0, err
	}

	return realized + unmatched, nil
}

func (r *TaxRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.Begin(ctx)
}

type IncomeEventType string

const (
	IncomeEventAirdrop     IncomeEventType = "AIRDROP"
	IncomeEventStakeReward IncomeEventType = "STAKE_REWARD"
	IncomeEventMiningReward IncomeEventType = "MINING_REWARD"
)

type IncomeEventInsert struct {
	UserID       string
	EventType    IncomeEventType
	Asset        string
	QtyText      string
	FMVPaise     int64
	OccurredAt   time.Time
	ReferenceID  string
	GroupID      *string
	Source       *string
}

func (r *TaxRepository) InsertIncomeEvent(ctx context.Context, tx pgx.Tx, in IncomeEventInsert) error {
	now := time.Now().UTC()

	var gid interface{} = nil
	if in.GroupID != nil && *in.GroupID != "" {
		gid = *in.GroupID
	}
	var src interface{} = nil
	if in.Source != nil && *in.Source != "" {
		src = *in.Source
	}

	_, err := tx.Exec(ctx, `
		INSERT INTO tax_income_events (
			id, user_id, event_type, asset, qty, fmv_inr_paise,
			occurred_at, reference_id, group_id, source, created_at
		) VALUES ($1, $2, $3, $4, $5::numeric, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (user_id, reference_id, event_type, asset) DO NOTHING
	`, uuid.New(), in.UserID, string(in.EventType), in.Asset, in.QtyText, in.FMVPaise,
		in.OccurredAt.UTC(), in.ReferenceID, gid, src, now)
	return err
}

type IncomeEventRow struct {
	EventType   string
	Asset       string
	QtyText     string
	FMVPaise    int64
	OccurredAt  time.Time
	ReferenceID string
	GroupID     *string
	Source      *string
}

func (r *TaxRepository) ListIncomeEventsInRange(
	ctx context.Context,
	userID string,
	from time.Time,
	to time.Time,
	limit int,
) ([]IncomeEventRow, error) {
	if limit <= 0 || limit > 10_000 {
		limit = 10_000
	}
	rows, err := r.pool.Query(ctx, `
		SELECT event_type, asset, qty::text, fmv_inr_paise, occurred_at,
		       reference_id, group_id, source
		FROM tax_income_events
		WHERE user_id = $1
		  AND occurred_at >= $2
		  AND occurred_at < $3
		ORDER BY occurred_at ASC, reference_id ASC
		LIMIT $4
	`, userID, from.UTC(), to.UTC(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []IncomeEventRow
	for rows.Next() {
		var r IncomeEventRow
		if err := rows.Scan(
			&r.EventType,
			&r.Asset,
			&r.QtyText,
			&r.FMVPaise,
			&r.OccurredAt,
			&r.ReferenceID,
			&r.GroupID,
			&r.Source,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type RawRecordFilter struct {
	UserID      string
	ReferenceID string
	Source      string
	Limit       int
}

type RawRecordRow struct {
	ReferenceID string          `json:"reference_id"`
	Source      string          `json:"source"`
	Payload     json.RawMessage `json:"payload"`
	ReceivedAt  time.Time       `json:"received_at"`
}

func (r *TaxRepository) ListRawRecords(ctx context.Context, f RawRecordFilter) ([]RawRecordRow, error) {
	if f.Limit <= 0 || f.Limit > 500 {
		f.Limit = 100
	}

	args := []any{f.UserID}
	where := "user_id = $1"

	if f.ReferenceID != "" {
		args = append(args, f.ReferenceID)
		where += fmt.Sprintf(" AND reference_id = $%d", len(args))
	}
	if f.Source != "" {
		args = append(args, f.Source)
		where += fmt.Sprintf(" AND source = $%d", len(args))
	}

	args = append(args, f.Limit)
	limitArg := len(args)

	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT reference_id, source, payload, received_at
		FROM pipeline_raw_records
		WHERE %s
		ORDER BY received_at DESC, reference_id DESC
		LIMIT $%d
	`, where, limitArg), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]RawRecordRow, 0)
	for rows.Next() {
		var rr RawRecordRow
		if err := rows.Scan(&rr.ReferenceID, &rr.Source, &rr.Payload, &rr.ReceivedAt); err != nil {
			return nil, err
		}
		rr.ReceivedAt = rr.ReceivedAt.UTC()
		out = append(out, rr)
	}
	return out, rows.Err()
}

// WithUserLock takes a per-user advisory lock to serialize FIFO changes.
func (r *TaxRepository) WithUserLock(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, userID)
	return err
}

// InboxTryInsert inserts an inbox row; returns false if already exists.
func (r *TaxRepository) InboxTryInsert(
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
		INSERT INTO tax_event_inbox (
			id, topic, partition, message_offset, message_key, payload, received_at
		) VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7)
		ON CONFLICT (topic, partition, message_offset) DO NOTHING
	`, id, topic, partition, offset, mk, payload, now)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() == 1, nil
}

func (r *TaxRepository) InboxMarkProcessed(
	ctx context.Context,
	tx pgx.Tx,
	topic string,
	partition int,
	offset int64,
) error {
	_, err := tx.Exec(ctx, `
		UPDATE tax_event_inbox
		SET processed_at = $4, error = NULL
		WHERE topic = $1 AND partition = $2 AND message_offset = $3
	`, topic, partition, offset, time.Now().UTC())
	return err
}

func (r *TaxRepository) InboxMarkFailed(
	ctx context.Context,
	tx pgx.Tx,
	topic string,
	partition int,
	offset int64,
	errMsg string,
) error {
	_, err := tx.Exec(ctx, `
		UPDATE tax_event_inbox
		SET processed_at = $4, error = $5
		WHERE topic = $1 AND partition = $2 AND message_offset = $3
	`, topic, partition, offset, time.Now().UTC(), errMsg)
	return err
}

type OpenLotRow struct {
	BuyEntryID          string
	Asset               string
	LotSource           string
	BuyOccurredAt       time.Time
	QtyRemainingText    string
	CostRemainingPaise  int64
}

func (r *TaxRepository) ListOpenLotsForUpdate(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
	asset string,
	lotSource string,
) ([]OpenLotRow, error) {
	rows, err := tx.Query(ctx, `
		SELECT buy_entry_id,
		       asset,
		       lot_source,
		       buy_occurred_at,
		       qty_remaining::text,
		       cost_remaining_paise
		FROM tax_open_lots
		WHERE user_id = $1 AND asset = $2 AND lot_source = $3
		ORDER BY buy_occurred_at ASC, buy_entry_id ASC
		FOR UPDATE
	`, userID, asset, lotSource)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []OpenLotRow
	for rows.Next() {
		var row OpenLotRow
		if err := rows.Scan(
			&row.BuyEntryID,
			&row.Asset,
			&row.LotSource,
			&row.BuyOccurredAt,
			&row.QtyRemainingText,
			&row.CostRemainingPaise,
		); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *TaxRepository) ListOpenLots(
	ctx context.Context,
	userID string,
	asset string,
	lotSource string,
) ([]OpenLotRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT buy_entry_id,
		       asset,
		       lot_source,
		       buy_occurred_at,
		       qty_remaining::text,
		       cost_remaining_paise
		FROM tax_open_lots
		WHERE user_id = $1 AND asset = $2 AND lot_source = $3
		ORDER BY buy_occurred_at ASC, buy_entry_id ASC
	`, userID, asset, lotSource)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []OpenLotRow
	for rows.Next() {
		var row OpenLotRow
		if err := rows.Scan(
			&row.BuyEntryID,
			&row.Asset,
			&row.LotSource,
			&row.BuyOccurredAt,
			&row.QtyRemainingText,
			&row.CostRemainingPaise,
		); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *TaxRepository) ReplaceOpenLots(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
	asset string,
	lotSource string,
	lots []OpenLotRow,
) error {
	if _, err := tx.Exec(ctx, `
		DELETE FROM tax_open_lots
		WHERE user_id = $1 AND asset = $2 AND lot_source = $3
	`, userID, asset, lotSource); err != nil {
		return err
	}

	now := time.Now().UTC()
	for _, lot := range lots {
		_, err := tx.Exec(ctx, `
			INSERT INTO tax_open_lots (
				id, user_id, asset, lot_source, buy_entry_id, buy_occurred_at,
				qty_remaining, cost_remaining_paise, created_at, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7::numeric, $8, $9, $9)
		`, uuid.New(), userID, asset, lotSource, lot.BuyEntryID, lot.BuyOccurredAt.UTC(),
			lot.QtyRemainingText, lot.CostRemainingPaise, now)
		if err != nil {
			return err
		}
	}
	return nil
}

type RealizedGainInsert struct {
	UserID         string
	Asset          string
	SellEntryID    string
	BuyEntryID     string
	MatchedQtyText string
	ProceedsPaise  int64
	CostPaise      int64
	FeePaise       int64
	ProfitPaise    int64
	SellOccurredAt time.Time
	BuyOccurredAt  time.Time
	TaxPaise       int64
	TDSPaise       int64
}

func (r *TaxRepository) InsertRealizedGain(ctx context.Context, tx pgx.Tx, in RealizedGainInsert) error {
	now := time.Now().UTC()
	_, err := tx.Exec(ctx, `
		INSERT INTO realized_gains (
			id, user_id, asset, sell_entry_id, buy_entry_id,
			matched_qty, proceeds_paise, cost_paise, fee_paise, profit_paise,
			sell_occurred_at, buy_occurred_at, tax_paise, tds_paise, created_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6::numeric, $7, $8, $9, $10,
			$11, $12, $13, $14, $15
		)
		ON CONFLICT (user_id, sell_entry_id, buy_entry_id) DO NOTHING
	`, uuid.New(), in.UserID, in.Asset, in.SellEntryID, in.BuyEntryID,
		in.MatchedQtyText, in.ProceedsPaise, in.CostPaise, in.FeePaise,
		in.ProfitPaise, in.SellOccurredAt.UTC(), in.BuyOccurredAt.UTC(),
		in.TaxPaise, in.TDSPaise, now)
	return err
}

type UnmatchedSellInsert struct {
	UserID        string
	Asset         string
	SellEntryID   string
	OccurredAt    time.Time
	QtyText       string
	ProceedsPaise int64
	FeePaise      int64
}

func (r *TaxRepository) InsertUnmatchedSell(ctx context.Context, tx pgx.Tx, in UnmatchedSellInsert) error {
	now := time.Now().UTC()
	_, err := tx.Exec(ctx, `
		INSERT INTO tax_unmatched_sells (
			id, user_id, asset, sell_entry_id, occurred_at,
			qty, proceeds_paise, fee_paise, created_at
		) VALUES ($1, $2, $3, $4, $5, $6::numeric, $7, $8, $9)
		ON CONFLICT (user_id, sell_entry_id) DO NOTHING
	`, uuid.New(), in.UserID, in.Asset, in.SellEntryID, in.OccurredAt.UTC(),
		in.QtyText, in.ProceedsPaise, in.FeePaise, now)
	return err
}

type UnmatchedRow struct {
	Asset         string
	SellEntryID   string
	OccurredAt    time.Time
	QtyText       string
	ProceedsPaise int64
	FeePaise      int64
}

func (r *TaxRepository) ListUnmatched(ctx context.Context, userID string, limit int) ([]UnmatchedRow, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx, `
		SELECT asset, sell_entry_id, occurred_at, qty::text, proceeds_paise, fee_paise
		FROM tax_unmatched_sells
		WHERE user_id = $1
		ORDER BY occurred_at DESC, sell_entry_id DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []UnmatchedRow
	for rows.Next() {
		var u UnmatchedRow
		if err := rows.Scan(&u.Asset, &u.SellEntryID, &u.OccurredAt, &u.QtyText, &u.ProceedsPaise, &u.FeePaise); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *TaxRepository) AddToSummary(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
	occurredAt time.Time,
	proceedsPaise int64,
	profitPaise int64,
	taxPaise int64,
	tdsPaise int64,
) error {
	monthStart := time.Date(occurredAt.Year(), occurredAt.Month(), 1, 0, 0, 0, 0, time.UTC)
	yearStart := time.Date(occurredAt.Year(), time.January, 1, 0, 0, 0, 0, time.UTC)
	now := time.Now().UTC()

	for _, p := range []struct {
		typ   string
		start time.Time
	}{
		{typ: "MONTH", start: monthStart},
		{typ: "YEAR", start: yearStart},
	} {
		_, err := tx.Exec(ctx, `
			INSERT INTO tax_summary (
				id, user_id, period_type, period_start,
				total_proceeds_paise, total_profit_paise,
				total_tax_paise, total_tds_paise, updated_at
			) VALUES ($1, $2, $3, $4::date, $5, $6, $7, $8, $9)
			ON CONFLICT (user_id, period_type, period_start)
			DO UPDATE SET
				total_proceeds_paise = tax_summary.total_proceeds_paise + EXCLUDED.total_proceeds_paise,
				total_profit_paise   = tax_summary.total_profit_paise + EXCLUDED.total_profit_paise,
				total_tax_paise      = tax_summary.total_tax_paise + EXCLUDED.total_tax_paise,
				total_tds_paise      = tax_summary.total_tds_paise + EXCLUDED.total_tds_paise,
				updated_at           = EXCLUDED.updated_at
		`, uuid.New(), userID, p.typ, p.start, proceedsPaise, profitPaise, taxPaise, tdsPaise, now)
		if err != nil {
			return err
		}
	}
	return nil
}

type OutboxRow struct {
	ID         uuid.UUID
	Topic      string
	MessageKey *string
	Payload    []byte
}

func (r *TaxRepository) OutboxEnqueue(
	ctx context.Context,
	tx pgx.Tx,
	topic string,
	messageKey *string,
	payload []byte,
) error {
	now := time.Now().UTC()
	var mk interface{} = nil
	if messageKey != nil && *messageKey != "" {
		mk = *messageKey
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO tax_event_outbox (id, topic, message_key, payload, created_at)
		VALUES ($1, $2, $3, $4::jsonb, $5)
	`, uuid.New(), topic, mk, payload, now)
	return err
}

func (r *TaxRepository) OutboxFetchUnpublished(ctx context.Context, limit int) ([]OutboxRow, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, topic, message_key, payload::text
		FROM tax_event_outbox
		WHERE published_at IS NULL
		ORDER BY created_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []OutboxRow
	for rows.Next() {
		var id uuid.UUID
		var topic string
		var mk *string
		var payloadText string
		if err := rows.Scan(&id, &topic, &mk, &payloadText); err != nil {
			return nil, err
		}
		out = append(out, OutboxRow{
			ID:         id,
			Topic:      topic,
			MessageKey: mk,
			Payload:    []byte(payloadText),
		})
	}
	return out, rows.Err()
}

func (r *TaxRepository) OutboxMarkPublished(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE tax_event_outbox
		SET published_at = $2, last_error = NULL
		WHERE id = $1
	`, id, time.Now().UTC())
	return err
}

func (r *TaxRepository) OutboxMarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE tax_event_outbox
		SET publish_attempts = publish_attempts + 1,
		    last_error = $2
		WHERE id = $1
	`, id, errMsg)
	return err
}

func (r *TaxRepository) InsertInsightDeduped(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
	insightKey string,
	payload []byte,
) (bool, error) {
	now := time.Now().UTC()
	ct, err := tx.Exec(ctx, `
		INSERT INTO tax_insights (id, user_id, insight_key, payload, created_at)
		VALUES ($1, $2, $3, $4::jsonb, $5)
		ON CONFLICT (user_id, insight_key) DO NOTHING
	`, uuid.New(), userID, insightKey, payload, now)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() == 1, nil
}

func (r *TaxRepository) InsightTryRateLimit(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
	insightType string,
	minInterval time.Duration,
	maxPerDay int,
) (bool, error) {
	if minInterval <= 0 {
		minInterval = 5 * time.Minute
	}
	if maxPerDay <= 0 {
		maxPerDay = 10
	}

	now := time.Now().UTC()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	var allowed bool
	err := tx.QueryRow(ctx, `
		INSERT INTO tax_insight_state (user_id, insight_type, last_sent_at, day_start, sent_count)
		VALUES ($1, $2, $3, $4::date, 1)
		ON CONFLICT (user_id, insight_type)
		DO UPDATE SET
			last_sent_at = CASE
				WHEN tax_insight_state.day_start <> EXCLUDED.day_start THEN EXCLUDED.last_sent_at
				WHEN (EXCLUDED.last_sent_at - tax_insight_state.last_sent_at) >= ($5::interval)
				     AND tax_insight_state.sent_count < $6
				THEN EXCLUDED.last_sent_at
				ELSE tax_insight_state.last_sent_at
			END,
			day_start = CASE
				WHEN tax_insight_state.day_start <> EXCLUDED.day_start THEN EXCLUDED.day_start
				ELSE tax_insight_state.day_start
			END,
			sent_count = CASE
				WHEN tax_insight_state.day_start <> EXCLUDED.day_start THEN 1
				WHEN (EXCLUDED.last_sent_at - tax_insight_state.last_sent_at) >= ($5::interval)
				     AND tax_insight_state.sent_count < $6
				THEN tax_insight_state.sent_count + 1
				ELSE tax_insight_state.sent_count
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
	`, userID, insightType, now, dayStart, minInterval.String(), maxPerDay).Scan(&allowed)
	if err != nil {
		return false, err
	}
	return allowed, nil
}

type LedgerTrade struct {
	EntryID      string
	UserID       string
	Asset        string
	TransactionType string
	Kind         string // "BUY" or "SELL"
	IsTaxable    bool
	Source       string
	Counterparty string
	OrderID      string
	TradeID      string
	QtyText      string
	ValueINRText string
	FeeINRText   string
	OccurredAt   time.Time
}

// ListLedgerTrades reads from truth ledger (shared DB) and produces events for tax
// calculation + holdings.
//
// Classification logic:
// - If the group has an INR leg, it is considered a BUY/SELL trade and is taxable.
// - Otherwise:
//   - INFLOW is treated as DEPOSIT (non-taxable BUY for holdings)
//   - OUTFLOW is treated as WITHDRAWAL (non-taxable SELL for holdings)
// - TRANSFER groups (both INFLOW and OUTFLOW of same asset in same group without INR)
//   are ignored by excluding groups that have both directions.
func (r *TaxRepository) ListLedgerTrades(ctx context.Context, userID string) ([]LedgerTrade, error) {
	rows, err := r.pool.Query(ctx, `
		WITH group_flags AS (
			SELECT user_id,
			       group_id,
			       BOOL_OR(asset = 'INR') AS has_inr,
			       BOOL_OR(entry_type = 'INFLOW') AS has_inflow,
			       BOOL_OR(entry_type = 'OUTFLOW') AS has_outflow
			FROM ledger_entries
			WHERE user_id = $1
			GROUP BY user_id, group_id
		),
		classified AS (
			SELECT le.reference_id AS entry_id,
			       le.user_id,
			       le.asset,
			       le.entry_type,
			       COALESCE(le.metadata->>'transaction_type', CASE
			           WHEN gf.has_inr = true AND le.entry_type = 'INFLOW' THEN 'BUY'
			           WHEN gf.has_inr = true AND le.entry_type = 'OUTFLOW' THEN 'SELL'
			           WHEN gf.has_inr = false AND gf.has_outflow = false AND le.entry_type = 'INFLOW' THEN 'DEPOSIT'
			           WHEN gf.has_inr = false AND gf.has_inflow = false AND le.entry_type = 'OUTFLOW' THEN 'WITHDRAWAL'
			           ELSE le.entry_type
			       END) AS transaction_type,
			       CASE
			         WHEN COALESCE(le.metadata->>'transaction_type', '') IN ('SWAP', 'GIFT')
			           THEN CASE
			             WHEN le.entry_type = 'INFLOW' THEN 'BUY'
			             WHEN le.entry_type = 'OUTFLOW' THEN 'SELL'
			           END
			         WHEN COALESCE(le.metadata->>'transaction_type', '') = 'SPEND' THEN 'SELL'
			         WHEN le.entry_type = 'INFLOW' THEN 'BUY'
			         WHEN le.entry_type = 'OUTFLOW' THEN 'SELL'
			       END AS kind,
			       CASE
			         WHEN COALESCE(le.metadata->>'transaction_type', CASE
			           WHEN gf.has_inr = true AND le.entry_type = 'INFLOW' THEN 'BUY'
			           WHEN gf.has_inr = true AND le.entry_type = 'OUTFLOW' THEN 'SELL'
			           WHEN gf.has_inr = false AND gf.has_outflow = false AND le.entry_type = 'INFLOW' THEN 'DEPOSIT'
			           WHEN gf.has_inr = false AND gf.has_inflow = false AND le.entry_type = 'OUTFLOW' THEN 'WITHDRAWAL'
			           ELSE le.entry_type
			         END) IN ('SELL', 'SPEND')
			           THEN TRUE
			         WHEN COALESCE(le.metadata->>'transaction_type', '') = 'SWAP' AND le.entry_type = 'OUTFLOW'
			           THEN TRUE
			         ELSE FALSE
			       END AS is_taxable,
			       COALESCE(le.source, '') AS source,
			       COALESCE(le.counterparty, '') AS counterparty,
			       COALESCE(le.metadata->>'order_id', '') AS order_id,
			       COALESCE(le.metadata->>'trade_id', '') AS trade_id,
			       le.amount::text AS qty,
			       COALESCE(le.value_in_inr, 0)::text AS value_in_inr,
			       '0' AS fee_in_inr,
			       le.occurred_at,
			       gf.has_inr,
			       gf.has_inflow,
			       gf.has_outflow
			FROM ledger_entries le
			JOIN group_flags gf
			  ON gf.user_id = le.user_id AND gf.group_id = le.group_id
			WHERE le.user_id = $1
			  AND le.asset <> 'INR'
			  AND le.entry_type IN ('INFLOW', 'OUTFLOW')
		)
		SELECT entry_id,
		       user_id,
		       asset,
		       transaction_type,
		       kind,
		       is_taxable,
		       source,
		       counterparty,
		       order_id,
		       trade_id,
		       qty,
		       value_in_inr,
		       fee_in_inr,
		       occurred_at
		FROM classified
		WHERE NOT (
			has_inr = false
			AND has_inflow = true
			AND has_outflow = true
			AND transaction_type NOT IN ('SWAP', 'GIFT')
		)
		ORDER BY occurred_at ASC, entry_id ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []LedgerTrade
	for rows.Next() {
		var t LedgerTrade
		if err := rows.Scan(
			&t.EntryID,
			&t.UserID,
			&t.Asset,
			&t.TransactionType,
			&t.Kind,
			&t.IsTaxable,
			&t.Source,
			&t.Counterparty,
			&t.OrderID,
			&t.TradeID,
			&t.QtyText,
			&t.ValueINRText,
			&t.FeeINRText,
			&t.OccurredAt,
		); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// DeleteUserTaxState clears computed state to allow deterministic recompute.
func (r *TaxRepository) DeleteUserTaxState(ctx context.Context, tx pgx.Tx, userID string) error {
	for _, q := range []string{
		`DELETE FROM realized_gains WHERE user_id = $1`,
		`DELETE FROM tax_open_lots WHERE user_id = $1`,
		`DELETE FROM tax_summary WHERE user_id = $1`,
		`DELETE FROM tax_income_events WHERE user_id = $1`,
		`DELETE FROM tax_insights WHERE user_id = $1`,
		`DELETE FROM tax_unmatched_sells WHERE user_id = $1`,
		`DELETE FROM tax_insight_state WHERE user_id = $1`,
	} {
		if _, err := tx.Exec(ctx, q, userID); err != nil {
			return err
		}
	}
	return nil
}

type SummaryRow struct {
	PeriodStart   time.Time
	ProceedsPaise int64
	ProfitPaise   int64
	TaxPaise      int64
	TDSPaise      int64
}

func (r *TaxRepository) MonthlySummaryInRange(
	ctx context.Context,
	userID string,
	from time.Time,
	to time.Time,
) ([]SummaryRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT date_trunc('month', sell_occurred_at)::date AS period_start,
		       COALESCE(SUM(proceeds_paise), 0)::bigint,
		       COALESCE(SUM(profit_paise), 0)::bigint,
		       COALESCE(SUM(tax_paise), 0)::bigint,
		       COALESCE(SUM(tds_paise), 0)::bigint
		FROM realized_gains
		WHERE user_id = $1
		  AND sell_occurred_at >= $2
		  AND sell_occurred_at < $3
		GROUP BY 1
		ORDER BY 1 ASC
	`, userID, from.UTC(), to.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SummaryRow
	for rows.Next() {
		var row SummaryRow
		var periodStart time.Time
		if err := rows.Scan(&periodStart, &row.ProceedsPaise, &row.ProfitPaise, &row.TaxPaise, &row.TDSPaise); err != nil {
			return nil, err
		}
		row.PeriodStart = periodStart.UTC()
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *TaxRepository) SummaryInRange(
	ctx context.Context,
	userID string,
	from time.Time,
	to time.Time,
) (SummaryRow, error) {
	var row SummaryRow
	err := r.pool.QueryRow(ctx, `
		SELECT $2::timestamptz AS period_start,
		       COALESCE(SUM(proceeds_paise), 0)::bigint,
		       COALESCE(SUM(profit_paise), 0)::bigint,
		       COALESCE(SUM(tax_paise), 0)::bigint,
		       COALESCE(SUM(tds_paise), 0)::bigint
		FROM realized_gains
		WHERE user_id = $1
		  AND sell_occurred_at >= $2
		  AND sell_occurred_at < $3
	`, userID, from.UTC(), to.UTC()).Scan(&row.PeriodStart, &row.ProceedsPaise, &row.ProfitPaise, &row.TaxPaise, &row.TDSPaise)
	if err != nil {
		return SummaryRow{}, err
	}
	row.PeriodStart = row.PeriodStart.UTC()
	return row, nil
}

func (r *TaxRepository) MonthlySummary(ctx context.Context, userID string, year int) ([]SummaryRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT date_trunc('month', sell_occurred_at)::date AS period_start,
		       COALESCE(SUM(proceeds_paise), 0)::bigint,
		       COALESCE(SUM(profit_paise), 0)::bigint,
		       COALESCE(SUM(tax_paise), 0)::bigint,
		       COALESCE(SUM(tds_paise), 0)::bigint
		FROM realized_gains
		WHERE user_id = $1
		  AND EXTRACT(YEAR FROM sell_occurred_at) = $2
		GROUP BY 1
		ORDER BY 1 ASC
	`, userID, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SummaryRow
	for rows.Next() {
		var row SummaryRow
		var periodStart time.Time
		if err := rows.Scan(&periodStart, &row.ProceedsPaise, &row.ProfitPaise, &row.TaxPaise, &row.TDSPaise); err != nil {
			return nil, err
		}
		row.PeriodStart = periodStart.UTC()
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *TaxRepository) YearlySummary(ctx context.Context, userID string, year int) (SummaryRow, error) {
	var row SummaryRow
	err := r.pool.QueryRow(ctx, `
		SELECT make_date($2, 1, 1) AS period_start,
		       COALESCE(SUM(proceeds_paise), 0)::bigint,
		       COALESCE(SUM(profit_paise), 0)::bigint,
		       COALESCE(SUM(tax_paise), 0)::bigint,
		       COALESCE(SUM(tds_paise), 0)::bigint
		FROM realized_gains
		WHERE user_id = $1
		  AND EXTRACT(YEAR FROM sell_occurred_at) = $2
	`, userID, year).Scan(&row.PeriodStart, &row.ProceedsPaise, &row.ProfitPaise, &row.TaxPaise, &row.TDSPaise)
	if err != nil {
		return SummaryRow{}, err
	}
	row.PeriodStart = row.PeriodStart.UTC()
	return row, nil
}

type RealizedRow struct {
	Asset          string
	SellEntryID    string
	BuyEntryID     string
	MatchedQtyText string
	ProceedsPaise  int64
	CostPaise      int64
	FeePaise       int64
	ProfitPaise    int64
	TaxPaise       int64
	TDSPaise       int64
	ActualTDSPaise *int64
	SellOccurredAt time.Time
	BuyOccurredAt  time.Time

	SellSource          string
	BuySource           string
	SellCounterparty    string
	BuyCounterparty     string
	SellGroupID         string
	BuyGroupID          string
	SellOrderID         string
	BuyOrderID          string
	SellTradeID         string
	BuyTradeID          string
	SellTransactionType string
	BuyTransactionType  string
}

type ScheduleVDARow struct {
	Asset           string
	SellEntryID     string
	BuyEntryID      string
	MatchedQtyText  string
	ProceedsPaise   int64
	CostPaise       int64
	FeePaise        int64
	ProfitPaise     int64
	TaxPaise        int64
	TDSPaise        int64
	ActualTDSPaise  *int64
	SellOccurredAt  time.Time
	BuyOccurredAt   time.Time
	SellSource      string
	BuySource       string
	SellCounterparty string
	BuyCounterparty  string
	SellGroupID     string
	BuyGroupID      string
	SellOrderID     string
	BuyOrderID      string
	SellTradeID     string
	BuyTradeID      string
	SellTransactionType string
	BuyTransactionType  string
}

func (r *TaxRepository) ListRealized(ctx context.Context, userID string, limit int) ([]RealizedRow, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx, `
		SELECT asset,
		       sell_entry_id,
		       buy_entry_id,
		       matched_qty::text,
		       proceeds_paise,
		       cost_paise,
		       fee_paise,
		       profit_paise,
		       tax_paise,
		       tds_paise,
		       (SELECT MAX(t.tds_paise) FROM tax_tds_deductions t WHERE t.user_id = realized_gains.user_id AND t.sell_entry_id = realized_gains.sell_entry_id) AS actual_tds_paise,
		       sell_occurred_at,
		       buy_occurred_at,
		       COALESCE((SELECT MAX(le.source) FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.sell_entry_id), '') AS sell_source,
		       COALESCE((SELECT MAX(le.source) FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.buy_entry_id), '') AS buy_source,
		       COALESCE((SELECT MAX(le.counterparty) FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.sell_entry_id), '') AS sell_counterparty,
		       COALESCE((SELECT MAX(le.counterparty) FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.buy_entry_id), '') AS buy_counterparty,
		       COALESCE((SELECT MAX(le.group_id) FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.sell_entry_id), '') AS sell_group_id,
		       COALESCE((SELECT MAX(le.group_id) FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.buy_entry_id), '') AS buy_group_id,
		       COALESCE((SELECT MAX(le.metadata->>'order_id') FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.sell_entry_id), '') AS sell_order_id,
		       COALESCE((SELECT MAX(le.metadata->>'order_id') FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.buy_entry_id), '') AS buy_order_id,
		       COALESCE((SELECT MAX(le.metadata->>'trade_id') FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.sell_entry_id), '') AS sell_trade_id,
		       COALESCE((SELECT MAX(le.metadata->>'trade_id') FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.buy_entry_id), '') AS buy_trade_id,
		       COALESCE((SELECT MAX(le.metadata->>'transaction_type') FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.sell_entry_id), '') AS sell_transaction_type,
		       COALESCE((SELECT MAX(le.metadata->>'transaction_type') FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.buy_entry_id), '') AS buy_transaction_type
		FROM realized_gains
		WHERE user_id = $1
		ORDER BY sell_occurred_at DESC, sell_entry_id DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []RealizedRow
	for rows.Next() {
		var rr RealizedRow
		if err := rows.Scan(
			&rr.Asset,
			&rr.SellEntryID,
			&rr.BuyEntryID,
			&rr.MatchedQtyText,
			&rr.ProceedsPaise,
			&rr.CostPaise,
			&rr.FeePaise,
			&rr.ProfitPaise,
			&rr.TaxPaise,
			&rr.TDSPaise,
			&rr.ActualTDSPaise,
			&rr.SellOccurredAt,
			&rr.BuyOccurredAt,
			&rr.SellSource,
			&rr.BuySource,
			&rr.SellCounterparty,
			&rr.BuyCounterparty,
			&rr.SellGroupID,
			&rr.BuyGroupID,
			&rr.SellOrderID,
			&rr.BuyOrderID,
			&rr.SellTradeID,
			&rr.BuyTradeID,
			&rr.SellTransactionType,
			&rr.BuyTransactionType,
		); err != nil {
			return nil, err
		}
		out = append(out, rr)
	}
	return out, rows.Err()
}

func (r *TaxRepository) ListRealizedInRange(
	ctx context.Context,
	userID string,
	from time.Time,
	to time.Time,
	limit int,
) ([]RealizedRow, error) {
	if limit <= 0 || limit > 10_000 {
		limit = 10_000
	}
	rows, err := r.pool.Query(ctx, `
		SELECT asset,
		       sell_entry_id,
		       buy_entry_id,
		       matched_qty::text,
		       proceeds_paise,
		       cost_paise,
		       fee_paise,
		       profit_paise,
		       tax_paise,
		       tds_paise,
		       (SELECT MAX(t.tds_paise) FROM tax_tds_deductions t WHERE t.user_id = realized_gains.user_id AND t.sell_entry_id = realized_gains.sell_entry_id) AS actual_tds_paise,
		       sell_occurred_at,
		       buy_occurred_at,
		       COALESCE((SELECT MAX(le.source) FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.sell_entry_id), '') AS sell_source,
		       COALESCE((SELECT MAX(le.source) FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.buy_entry_id), '') AS buy_source,
		       COALESCE((SELECT MAX(le.counterparty) FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.sell_entry_id), '') AS sell_counterparty,
		       COALESCE((SELECT MAX(le.counterparty) FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.buy_entry_id), '') AS buy_counterparty,
		       COALESCE((SELECT MAX(le.group_id) FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.sell_entry_id), '') AS sell_group_id,
		       COALESCE((SELECT MAX(le.group_id) FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.buy_entry_id), '') AS buy_group_id,
		       COALESCE((SELECT MAX(le.metadata->>'order_id') FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.sell_entry_id), '') AS sell_order_id,
		       COALESCE((SELECT MAX(le.metadata->>'order_id') FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.buy_entry_id), '') AS buy_order_id,
		       COALESCE((SELECT MAX(le.metadata->>'trade_id') FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.sell_entry_id), '') AS sell_trade_id,
		       COALESCE((SELECT MAX(le.metadata->>'trade_id') FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.buy_entry_id), '') AS buy_trade_id,
		       COALESCE((SELECT MAX(le.metadata->>'transaction_type') FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.sell_entry_id), '') AS sell_transaction_type,
		       COALESCE((SELECT MAX(le.metadata->>'transaction_type') FROM ledger_entries le WHERE le.user_id = realized_gains.user_id AND le.reference_id = realized_gains.buy_entry_id), '') AS buy_transaction_type
		FROM realized_gains
		WHERE user_id = $1
		  AND sell_occurred_at >= $2
		  AND sell_occurred_at < $3
		ORDER BY sell_occurred_at ASC, sell_entry_id ASC, buy_entry_id ASC
		LIMIT $4
	`, userID, from.UTC(), to.UTC(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []RealizedRow
	for rows.Next() {
		var rr RealizedRow
		if err := rows.Scan(
			&rr.Asset,
			&rr.SellEntryID,
			&rr.BuyEntryID,
			&rr.MatchedQtyText,
			&rr.ProceedsPaise,
			&rr.CostPaise,
			&rr.FeePaise,
			&rr.ProfitPaise,
			&rr.TaxPaise,
			&rr.TDSPaise,
			&rr.ActualTDSPaise,
			&rr.SellOccurredAt,
			&rr.BuyOccurredAt,
			&rr.SellSource,
			&rr.BuySource,
			&rr.SellCounterparty,
			&rr.BuyCounterparty,
			&rr.SellGroupID,
			&rr.BuyGroupID,
			&rr.SellOrderID,
			&rr.BuyOrderID,
			&rr.SellTradeID,
			&rr.BuyTradeID,
			&rr.SellTransactionType,
			&rr.BuyTransactionType,
		); err != nil {
			return nil, err
		}
		out = append(out, rr)
	}
	return out, rows.Err()
}

func (r *TaxRepository) ListScheduleVDAInRange(
	ctx context.Context,
	userID string,
	from time.Time,
	to time.Time,
	limit int,
) ([]ScheduleVDARow, error) {
	if limit <= 0 || limit > 10_000 {
		limit = 10_000
	}
	rows, err := r.pool.Query(ctx, `
		SELECT rg.asset,
		       rg.sell_entry_id,
		       rg.buy_entry_id,
		       rg.matched_qty::text,
		       rg.proceeds_paise,
		       rg.cost_paise,
		       rg.fee_paise,
		       rg.profit_paise,
		       rg.tax_paise,
		       rg.tds_paise,
		       (SELECT MAX(t.tds_paise) FROM tax_tds_deductions t WHERE t.user_id = rg.user_id AND t.sell_entry_id = rg.sell_entry_id) AS actual_tds_paise,
		       rg.sell_occurred_at,
		       rg.buy_occurred_at,
		       COALESCE((SELECT MAX(le.source) FROM ledger_entries le WHERE le.user_id = rg.user_id AND le.reference_id = rg.sell_entry_id), '') AS sell_source,
		       COALESCE((SELECT MAX(le.source) FROM ledger_entries le WHERE le.user_id = rg.user_id AND le.reference_id = rg.buy_entry_id), '') AS buy_source,
		       COALESCE((SELECT MAX(le.counterparty) FROM ledger_entries le WHERE le.user_id = rg.user_id AND le.reference_id = rg.sell_entry_id), '') AS sell_counterparty,
		       COALESCE((SELECT MAX(le.counterparty) FROM ledger_entries le WHERE le.user_id = rg.user_id AND le.reference_id = rg.buy_entry_id), '') AS buy_counterparty,
		       COALESCE((SELECT MAX(le.group_id) FROM ledger_entries le WHERE le.user_id = rg.user_id AND le.reference_id = rg.sell_entry_id), '') AS sell_group_id,
		       COALESCE((SELECT MAX(le.group_id) FROM ledger_entries le WHERE le.user_id = rg.user_id AND le.reference_id = rg.buy_entry_id), '') AS buy_group_id,
		       COALESCE((SELECT MAX(le.metadata->>'order_id') FROM ledger_entries le WHERE le.user_id = rg.user_id AND le.reference_id = rg.sell_entry_id), '') AS sell_order_id,
		       COALESCE((SELECT MAX(le.metadata->>'order_id') FROM ledger_entries le WHERE le.user_id = rg.user_id AND le.reference_id = rg.buy_entry_id), '') AS buy_order_id,
		       COALESCE((SELECT MAX(le.metadata->>'trade_id') FROM ledger_entries le WHERE le.user_id = rg.user_id AND le.reference_id = rg.sell_entry_id), '') AS sell_trade_id,
		       COALESCE((SELECT MAX(le.metadata->>'trade_id') FROM ledger_entries le WHERE le.user_id = rg.user_id AND le.reference_id = rg.buy_entry_id), '') AS buy_trade_id,
		       COALESCE((SELECT MAX(le.metadata->>'transaction_type') FROM ledger_entries le WHERE le.user_id = rg.user_id AND le.reference_id = rg.sell_entry_id), '') AS sell_transaction_type,
		       COALESCE((SELECT MAX(le.metadata->>'transaction_type') FROM ledger_entries le WHERE le.user_id = rg.user_id AND le.reference_id = rg.buy_entry_id), '') AS buy_transaction_type
		FROM realized_gains rg
		WHERE rg.user_id = $1
		  AND rg.sell_occurred_at >= $2
		  AND rg.sell_occurred_at < $3
		ORDER BY rg.sell_occurred_at ASC, rg.sell_entry_id ASC, rg.buy_entry_id ASC
		LIMIT $4
	`, userID, from.UTC(), to.UTC(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ScheduleVDARow
	for rows.Next() {
		var rr ScheduleVDARow
		if err := rows.Scan(
			&rr.Asset,
			&rr.SellEntryID,
			&rr.BuyEntryID,
			&rr.MatchedQtyText,
			&rr.ProceedsPaise,
			&rr.CostPaise,
			&rr.FeePaise,
			&rr.ProfitPaise,
			&rr.TaxPaise,
			&rr.TDSPaise,
			&rr.ActualTDSPaise,
			&rr.SellOccurredAt,
			&rr.BuyOccurredAt,
			&rr.SellSource,
			&rr.BuySource,
			&rr.SellCounterparty,
			&rr.BuyCounterparty,
			&rr.SellGroupID,
			&rr.BuyGroupID,
			&rr.SellOrderID,
			&rr.BuyOrderID,
			&rr.SellTradeID,
			&rr.BuyTradeID,
			&rr.SellTransactionType,
			&rr.BuyTransactionType,
		); err != nil {
			return nil, err
		}
		out = append(out, rr)
	}
	return out, rows.Err()
}

type TDSDeductionUpsert struct {
	UserID      string
	SellEntryID string
	TDSPaise    int64
	DeductedAt  *time.Time
	Source      *string
}

func (r *TaxRepository) UpsertTDSDeduction(ctx context.Context, tx pgx.Tx, in TDSDeductionUpsert) error {
	now := time.Now().UTC()

	var deductedAt interface{} = nil
	if in.DeductedAt != nil && !in.DeductedAt.IsZero() {
		deductedAt = in.DeductedAt.UTC()
	}
	var src interface{} = nil
	if in.Source != nil && *in.Source != "" {
		src = *in.Source
	}

	_, err := tx.Exec(ctx, `
		INSERT INTO tax_tds_deductions (
			id, user_id, sell_entry_id, tds_paise, deducted_at, source, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id, sell_entry_id)
		DO UPDATE SET
			tds_paise = EXCLUDED.tds_paise,
			deducted_at = COALESCE(EXCLUDED.deducted_at, tax_tds_deductions.deducted_at),
			source = COALESCE(EXCLUDED.source, tax_tds_deductions.source)
	`, uuid.New(), in.UserID, in.SellEntryID, in.TDSPaise, deductedAt, src, now)
	return err
}

func ParseNumericToRat(s string) (*big.Rat, error) {
	r := new(big.Rat)
	if _, ok := r.SetString(s); !ok {
		return nil, fmt.Errorf("invalid numeric %q", s)
	}
	return r, nil
}

func INRStringToPaise(s string) (int64, error) {
	r, err := ParseNumericToRat(s)
	if err != nil {
		return 0, err
	}
	if r.Sign() < 0 {
		return 0, errors.New("negative INR not supported")
	}
	r.Mul(r, big.NewRat(100, 1))
	return roundRatToInt64(r)
}

func roundRatToInt64(r *big.Rat) (int64, error) {
	n := new(big.Int).Set(r.Num())
	d := new(big.Int).Set(r.Denom())
	if d.Sign() == 0 {
		return 0, errors.New("division by zero")
	}
	if n.Sign() < 0 {
		return 0, errors.New("negative not supported")
	}
	q, rem := new(big.Int).QuoRem(n, d, new(big.Int))
	rem.Mul(rem, big.NewInt(2))
	if rem.Cmp(d) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if !q.IsInt64() {
		return 0, errors.New("overflow")
	}
	return q.Int64(), nil
}


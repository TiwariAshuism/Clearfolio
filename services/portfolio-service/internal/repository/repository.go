package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/calculator"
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

func (r *Repository) WithUserLock(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, userID)
	return err
}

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
		INSERT INTO portfolio_event_inbox (
			id, topic, partition, message_offset, message_key, payload, received_at
		) VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7)
		ON CONFLICT (topic, partition, message_offset) DO NOTHING
	`, id, topic, partition, offset, mk, payload, now)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() == 1, nil
}

func (r *Repository) InboxMarkProcessed(ctx context.Context, tx pgx.Tx, topic string, partition int, offset int64) error {
	_, err := tx.Exec(ctx, `
		UPDATE portfolio_event_inbox
		SET processed_at = $4, error = NULL
		WHERE topic = $1 AND partition = $2 AND message_offset = $3
	`, topic, partition, offset, time.Now().UTC())
	return err
}

func (r *Repository) InboxMarkFailed(ctx context.Context, tx pgx.Tx, topic string, partition int, offset int64, errMsg string) error {
	_, err := tx.Exec(ctx, `
		UPDATE portfolio_event_inbox
		SET processed_at = $4, error = $5
		WHERE topic = $1 AND partition = $2 AND message_offset = $3
	`, topic, partition, offset, time.Now().UTC(), errMsg)
	return err
}

type HoldingRow struct {
	Asset          string
	QuantityText   string
	TotalCostPaise int64
}

func (r *Repository) GetHoldingForUpdate(ctx context.Context, tx pgx.Tx, userID string, asset string) (*HoldingRow, error) {
	var row HoldingRow
	err := tx.QueryRow(ctx, `
		SELECT asset, quantity::text, total_cost_basis_paise
		FROM portfolio_holdings
		WHERE user_id = $1 AND asset = $2
		FOR UPDATE
	`, userID, asset).Scan(&row.Asset, &row.QuantityText, &row.TotalCostPaise)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func (r *Repository) UpsertHolding(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
	asset string,
	qtyText string,
	totalCostPaise int64,
	avgCostPaisePerUnit *big.Rat,
) error {
	now := time.Now().UTC()

	avg := "0"
	if avgCostPaisePerUnit != nil {
		avg = avgCostPaisePerUnit.FloatString(18)
	}

	_, err := tx.Exec(ctx, `
		INSERT INTO portfolio_holdings (
			id, user_id, asset, quantity, total_cost_basis_paise,
			avg_cost_paise_per_unit, updated_at
		) VALUES ($1, $2, $3, $4::numeric, $5, $6::numeric, $7)
		ON CONFLICT (user_id, asset)
		DO UPDATE SET
			quantity = EXCLUDED.quantity,
			total_cost_basis_paise = EXCLUDED.total_cost_basis_paise,
			avg_cost_paise_per_unit = EXCLUDED.avg_cost_paise_per_unit,
			updated_at = EXCLUDED.updated_at
	`, uuid.New(), userID, asset, qtyText, totalCostPaise, avg, now)
	return err
}

func (r *Repository) DeleteHolding(ctx context.Context, tx pgx.Tx, userID string, asset string) error {
	_, err := tx.Exec(ctx, `
		DELETE FROM portfolio_holdings
		WHERE user_id = $1 AND asset = $2
	`, userID, asset)
	return err
}

func (r *Repository) ListHoldings(ctx context.Context, userID string) ([]HoldingRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT asset, quantity::text, total_cost_basis_paise
		FROM portfolio_holdings
		WHERE user_id = $1
		ORDER BY asset ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []HoldingRow
	for rows.Next() {
		var hr HoldingRow
		if err := rows.Scan(&hr.Asset, &hr.QuantityText, &hr.TotalCostPaise); err != nil {
			return nil, err
		}
		out = append(out, hr)
	}
	return out, rows.Err()
}

func (r *Repository) InsertSnapshot(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
	totalValuePaise int64,
	totalInvestedPaise int64,
	totalPNLPaise int64,
	prices map[string]float64,
) error {
	now := time.Now().UTC()
	payload, _ := json.Marshal(prices)
	_, err := tx.Exec(ctx, `
		INSERT INTO portfolio_snapshots (
			id, user_id, total_value_paise, total_invested_paise,
			total_unrealized_pnl_paise, prices, created_at
		) VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7)
	`, uuid.New(), userID, totalValuePaise, totalInvestedPaise, totalPNLPaise, payload, now)
	return err
}

type HistoryRow struct {
	CreatedAt          time.Time
	TotalValuePaise    int64
	TotalInvestedPaise int64
	TotalPNLPaise      int64
}

// LatestSnapshotCreatedAt returns the most recent snapshot time for a user, if any.
func (r *Repository) LatestSnapshotCreatedAt(
	ctx context.Context,
	userID string,
) (time.Time, bool, error) {
	var t time.Time
	err := r.pool.QueryRow(ctx, `
		SELECT created_at FROM portfolio_snapshots
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, userID).Scan(&t)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return time.Time{}, false, nil
		}
		return time.Time{}, false, err
	}
	return t.UTC(), true, nil
}

// InsertSnapshotCommitted persists one portfolio totals row (outside an existing tx).
func (r *Repository) InsertSnapshotCommitted(
	ctx context.Context,
	userID string,
	totalValuePaise int64,
	totalInvestedPaise int64,
	totalPNLPaise int64,
	prices map[string]float64,
) error {
	now := time.Now().UTC()
	payload, _ := json.Marshal(prices)
	_, err := r.pool.Exec(ctx, `
		INSERT INTO portfolio_snapshots (
			id, user_id, total_value_paise, total_invested_paise,
			total_unrealized_pnl_paise, prices, created_at
		) VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7)
	`, uuid.New(), userID, totalValuePaise, totalInvestedPaise, totalPNLPaise, payload, now)
	return err
}

func (r *Repository) ListHistory(ctx context.Context, userID string, limit int) ([]HistoryRow, error) {
	if limit <= 0 || limit > 2000 {
		limit = 200
	}
	rows, err := r.pool.Query(ctx, `
		SELECT created_at, total_value_paise, total_invested_paise, total_unrealized_pnl_paise
		FROM portfolio_snapshots
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []HistoryRow
	for rows.Next() {
		var hr HistoryRow
		if err := rows.Scan(&hr.CreatedAt, &hr.TotalValuePaise, &hr.TotalInvestedPaise, &hr.TotalPNLPaise); err != nil {
			return nil, err
		}
		hr.CreatedAt = hr.CreatedAt.UTC()
		out = append(out, hr)
	}
	return out, rows.Err()
}

func ParseNumericToRat(s string) (*big.Rat, error) {
	rat := new(big.Rat)
	if _, ok := rat.SetString(s); !ok {
		return nil, fmt.Errorf("invalid numeric %q", s)
	}
	return rat, nil
}

func HoldingToState(h *HoldingRow) (calculator.State, error) {
	if h == nil {
		return calculator.State{Qty: new(big.Rat), TotalCostPaise: 0}, nil
	}
	qty, err := ParseNumericToRat(h.QuantityText)
	if err != nil {
		return calculator.State{}, err
	}
	return calculator.State{Qty: qty, TotalCostPaise: h.TotalCostPaise}, nil
}

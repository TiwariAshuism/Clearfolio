//go:build integration

package parity_test

import (
	"context"
	"encoding/json"
	"math/big"
	"os"
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/calculator"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/consumer"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/handler"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/rules"
	"github.com/ashutoshkumar/crypto-app/shared/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type realizedRow struct {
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
	SellOccurredAt time.Time
	BuyOccurredAt  time.Time
}

type openLotRow struct {
	BuyEntryID         string
	Asset              string
	LotSource          string
	BuyOccurredAt      time.Time
	QtyRemainingText   string
	CostRemainingPaise int64
}

type unmatchedRow struct {
	Asset         string
	SellEntryID   string
	OccurredAt    time.Time
	QtyText       string
	ProceedsPaise int64
	FeePaise      int64
}

type summaryRow struct {
	PeriodType    string
	PeriodStart   time.Time
	ProceedsPaise int64
	ProfitPaise   int64
	TaxPaise      int64
	TDSPaise      int64
}

func TestParity_FeeByGroupStandaloneFee_RecomputeMatchesIncremental(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	pool := mustPool(t, ctx)
	defer pool.Close()

	repo := repository.NewPostgresTaxRepository(pool)
	ruleEngine := rules.NewIndiaVDARules(rules.DefaultTDSPolicy())

	userID := "parity-u-fee-group"
	cleanupUser(t, ctx, pool, repo, userID)

	// Truth-ledger style: standalone FEE in the same group as BUY+SELL.
	// Incremental path ignores standalone FEE entries, so recompute must behave
	// equivalently (fees must be attached to BUY/SELL to impact FIFO outputs).
	tsBuy := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	tsSell := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)
	group := "grp-fee-1"

	insertLedgerEntry(t, ctx, pool, ledgerEntry{
		UserID:      userID,
		EntryType:   "INFLOW",
		Asset:       "BTC",
		Amount:      "1",
		ValueINR:    "100.00",
		ReferenceID: "buy-1",
		GroupID:     group,
		OccurredAt:  tsBuy,
		Metadata:    map[string]any{"transaction_type": "BUY"},
	})
	insertLedgerEntry(t, ctx, pool, ledgerEntry{
		UserID:      userID,
		EntryType:   "OUTFLOW",
		Asset:       "BTC",
		Amount:      "1",
		ValueINR:    "150.00",
		ReferenceID: "sell-1",
		GroupID:     group,
		OccurredAt:  tsSell,
		Metadata:    map[string]any{"transaction_type": "SELL"},
	})
	insertLedgerEntry(t, ctx, pool, ledgerEntry{
		UserID:      userID,
		EntryType:   "FEE",
		Asset:       "INR",
		Amount:      "0",
		ValueINR:    "7.00",
		ReferenceID: "fee-1",
		GroupID:     group,
		OccurredAt:  tsSell,
	})

	runIncrementalFromLedgerTrades(t, ctx, repo, ruleEngine, userID)
	want := snapshotUserState(t, ctx, pool, userID)

	cleanupTaxStateOnly(t, ctx, repo, userID)
	runRecompute(t, ctx, repo, ruleEngine, userID)
	got := snapshotUserState(t, ctx, pool, userID)

	assertStateEqual(t, got, want)
}

func TestParity_SameTimestampOrdering_MatchesRecompute(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	pool := mustPool(t, ctx)
	defer pool.Close()

	repo := repository.NewPostgresTaxRepository(pool)
	policy := rules.DefaultTDSPolicy()
	// Make threshold small so TDS flips based on ordering.
	policy.ThresholdSpecifiedPaise = 1_00
	policy.ThresholdOtherPaise = 1_00
	ruleEngine := rules.NewIndiaVDARules(policy)

	userID := "parity-u-ordering"
	cleanupUser(t, ctx, pool, repo, userID)

	// Setup: one BUY lot, then two SELLs at same timestamp, different entry_id.
	// Ordering must be (time, entry_id) so prior proceeds for the second SELL
	// includes the first SELL.
	ts := time.Date(2026, time.May, 1, 12, 0, 0, 0, time.UTC)

	insertLedgerEntry(t, ctx, pool, ledgerEntry{
		UserID:      userID,
		EntryType:   "INFLOW",
		Asset:       "BTC",
		Amount:      "2",
		ValueINR:    "2.00",
		ReferenceID: "buy-1",
		GroupID:     "g1",
		OccurredAt:  ts.Add(-time.Hour),
		Metadata:    map[string]any{"transaction_type": "BUY"},
	})

	// Two sells at same time. "sell-a" should apply before "sell-b".
	insertLedgerEntry(t, ctx, pool, ledgerEntry{
		UserID:      userID,
		EntryType:   "OUTFLOW",
		Asset:       "BTC",
		Amount:      "1",
		ValueINR:    "2.00",
		ReferenceID: "sell-a",
		GroupID:     "g2",
		OccurredAt:  ts,
		Metadata:    map[string]any{"transaction_type": "SELL"},
	})
	insertLedgerEntry(t, ctx, pool, ledgerEntry{
		UserID:      userID,
		EntryType:   "OUTFLOW",
		Asset:       "BTC",
		Amount:      "1",
		ValueINR:    "2.00",
		ReferenceID: "sell-b",
		GroupID:     "g3",
		OccurredAt:  ts,
		Metadata:    map[string]any{"transaction_type": "SELL"},
	})

	runIncrementalFromLedgerTrades(t, ctx, repo, ruleEngine, userID)
	want := snapshotUserState(t, ctx, pool, userID)

	cleanupTaxStateOnly(t, ctx, repo, userID)
	runRecompute(t, ctx, repo, ruleEngine, userID)
	got := snapshotUserState(t, ctx, pool, userID)

	assertStateEqual(t, got, want)
}

func TestParity_FYBoundary_Mar31VsApr1(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	pool := mustPool(t, ctx)
	defer pool.Close()

	repo := repository.NewPostgresTaxRepository(pool)
	policy := rules.DefaultTDSPolicy()
	policy.Mode = rules.TDSPolicyNoThreshold
	ruleEngine := rules.NewIndiaVDARules(policy)

	userID := "parity-u-fy-boundary"
	cleanupUser(t, ctx, pool, repo, userID)

	// Buy enough to cover sells.
	insertLedgerEntry(t, ctx, pool, ledgerEntry{
		UserID:      userID,
		EntryType:   "INFLOW",
		Asset:       "ETH",
		Amount:      "2",
		ValueINR:    "2.00",
		ReferenceID: "buy-1",
		GroupID:     "g1",
		OccurredAt:  time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC),
		Metadata:    map[string]any{"transaction_type": "BUY"},
	})

	// Sell right before FY start and right after FY start.
	insertLedgerEntry(t, ctx, pool, ledgerEntry{
		UserID:      userID,
		EntryType:   "OUTFLOW",
		Asset:       "ETH",
		Amount:      "1",
		ValueINR:    "10.00",
		ReferenceID: "sell-mar31",
		GroupID:     "g2",
		OccurredAt:  time.Date(2026, time.March, 31, 23, 59, 59, 0, time.UTC),
		Metadata:    map[string]any{"transaction_type": "SELL"},
	})
	insertLedgerEntry(t, ctx, pool, ledgerEntry{
		UserID:      userID,
		EntryType:   "OUTFLOW",
		Asset:       "ETH",
		Amount:      "1",
		ValueINR:    "10.00",
		ReferenceID: "sell-apr1",
		GroupID:     "g3",
		OccurredAt:  time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC),
		Metadata:    map[string]any{"transaction_type": "SELL"},
	})

	runIncrementalFromLedgerTrades(t, ctx, repo, ruleEngine, userID)
	want := snapshotUserState(t, ctx, pool, userID)

	cleanupTaxStateOnly(t, ctx, repo, userID)
	runRecompute(t, ctx, repo, ruleEngine, userID)
	got := snapshotUserState(t, ctx, pool, userID)

	assertStateEqual(t, got, want)
}

func TestParity_UnmatchedSellCountsTowardPriorProceedsForLaterTDS(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	pool := mustPool(t, ctx)
	defer pool.Close()

	repo := repository.NewPostgresTaxRepository(pool)
	policy := rules.DefaultTDSPolicy()
	policy.Mode = rules.TDSPolicyThresholded
	policy.ThresholdSpecifiedPaise = 100_00
	policy.ThresholdOtherPaise = 100_00
	ruleEngine := rules.NewIndiaVDARules(policy)

	userID := "parity-u-unmatched-proceeds"
	cleanupUser(t, ctx, pool, repo, userID)

	// First SELL is unmatched but has proceeds large enough to cross threshold.
	insertLedgerEntry(t, ctx, pool, ledgerEntry{
		UserID:      userID,
		EntryType:   "OUTFLOW",
		Asset:       "BTC",
		Amount:      "1",
		ValueINR:    "200.00",
		ReferenceID: "sell-unmatched",
		GroupID:     "g1",
		OccurredAt:  time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC),
		Metadata:    map[string]any{"transaction_type": "SELL"},
	})

	// Then BUY + matched SELL; TDS should be computed with prior proceeds
	// including the unmatched SELL above.
	insertLedgerEntry(t, ctx, pool, ledgerEntry{
		UserID:      userID,
		EntryType:   "INFLOW",
		Asset:       "BTC",
		Amount:      "1",
		ValueINR:    "100.00",
		ReferenceID: "buy-1",
		GroupID:     "g2",
		OccurredAt:  time.Date(2026, time.May, 2, 0, 0, 0, 0, time.UTC),
		Metadata:    map[string]any{"transaction_type": "BUY"},
	})
	insertLedgerEntry(t, ctx, pool, ledgerEntry{
		UserID:      userID,
		EntryType:   "OUTFLOW",
		Asset:       "BTC",
		Amount:      "1",
		ValueINR:    "10.00",
		ReferenceID: "sell-matched",
		GroupID:     "g3",
		OccurredAt:  time.Date(2026, time.May, 3, 0, 0, 0, 0, time.UTC),
		Metadata:    map[string]any{"transaction_type": "SELL"},
	})

	runIncrementalFromLedgerTrades(t, ctx, repo, ruleEngine, userID)
	want := snapshotUserState(t, ctx, pool, userID)

	cleanupTaxStateOnly(t, ctx, repo, userID)
	runRecompute(t, ctx, repo, ruleEngine, userID)
	got := snapshotUserState(t, ctx, pool, userID)

	assertStateEqual(t, got, want)
}

// --- Harness helpers ---

func mustPool(t *testing.T, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TAX_SERVICE_INTEGRATION_DB_URL")
	if dsn == "" {
		t.Skip("TAX_SERVICE_INTEGRATION_DB_URL not set")
	}
	pool, err := db.NewPostgresPool(ctx, dsn)
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	return pool
}

func cleanupUser(t *testing.T, ctx context.Context, pool *pgxpool.Pool, repo *repository.TaxRepository, userID string) {
	t.Helper()
	cleanupTaxStateOnly(t, ctx, repo, userID)
	if _, err := pool.Exec(ctx, `DELETE FROM ledger_entries WHERE user_id = $1`, userID); err != nil {
		t.Fatalf("cleanup ledger_entries: %v", err)
	}
}

func cleanupTaxStateOnly(t *testing.T, ctx context.Context, repo *repository.TaxRepository, userID string) {
	t.Helper()
	tx, err := repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := repo.WithUserLock(ctx, tx, userID); err != nil {
		t.Fatalf("user lock: %v", err)
	}
	if err := repo.DeleteUserTaxState(ctx, tx, userID); err != nil {
		t.Fatalf("delete user state: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit cleanup: %v", err)
	}
}

type ledgerEntry struct {
	UserID      string
	EntryType   string
	Asset       string
	Amount      string
	ValueINR    string
	ReferenceID string
	GroupID     string
	OccurredAt  time.Time
	Source      string
	Counterparty string
	Metadata    map[string]any
}

func insertLedgerEntry(t *testing.T, ctx context.Context, pool *pgxpool.Pool, e ledgerEntry) {
	t.Helper()
	var meta any = nil
	if e.Metadata != nil {
		b, err := json.Marshal(e.Metadata)
		if err != nil {
			t.Fatalf("marshal metadata: %v", err)
		}
		meta = b
	}

	_, err := pool.Exec(ctx, `
		INSERT INTO ledger_entries (
			id, user_id, entry_type, asset, amount, value_in_inr,
			reference_id, group_id, occurred_at, created_at,
			source, counterparty, metadata
		) VALUES (
			$1, $2, $3, $4, $5::numeric, $6::numeric,
			$7, $8, $9, $10,
			NULLIF($11, ''), NULLIF($12, ''), $13::jsonb
		)
	`, uuid.New(), e.UserID, e.EntryType, e.Asset, e.Amount, e.ValueINR,
		e.ReferenceID, e.GroupID, e.OccurredAt.UTC(), time.Now().UTC(),
		e.Source, e.Counterparty, meta)
	if err != nil {
		t.Fatalf("insert ledger entry %s: %v", e.ReferenceID, err)
	}
}

func runIncrementalFromLedgerTrades(t *testing.T, ctx context.Context, repo *repository.TaxRepository, ruleEngine *rules.IndiaVDA, userID string) {
	t.Helper()
	trades, err := repo.ListLedgerTrades(ctx, userID)
	if err != nil {
		t.Fatalf("ListLedgerTrades: %v", err)
	}

	tx, err := repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := repo.WithUserLock(ctx, tx, userID); err != nil {
		t.Fatalf("user lock: %v", err)
	}

	for _, tr := range trades {
		entry, err := ledgerTradeToEntryForTest(userID, tr)
		if err != nil {
			t.Fatalf("ledgerTradeToEntry: %v", err)
		}
		if err := consumer.ApplyIncrementalForIntegrationTest(ctx, tx, repo, ruleEngine, nil, nil, entry, tr.IsTaxable); err != nil {
			t.Fatalf("apply incremental: %v", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit incremental: %v", err)
	}
}

func runRecompute(t *testing.T, ctx context.Context, repo *repository.TaxRepository, ruleEngine *rules.IndiaVDA, userID string) {
	t.Helper()
	h := handler.NewTaxHandler(repo, ruleEngine)
	if _, _, err := h.RecomputeUserInternal(ctx, userID); err != nil {
		t.Fatalf("recompute: %v", err)
	}
}

// ledgerTradeToEntryForTest is defined in this package to avoid coupling tests
// to handler internals, while still matching recompute conversion logic.
func ledgerTradeToEntryForTest(userID string, t repository.LedgerTrade) (calculator.LedgerEntry, error) {
	qty := new(big.Rat)
	if _, ok := qty.SetString(t.QtyText); !ok || qty.Sign() <= 0 {
		return calculator.LedgerEntry{}, errInvalidLedger("qty")
	}
	valuePaise, err := repository.INRStringToPaise(t.ValueINRText)
	if err != nil {
		return calculator.LedgerEntry{}, err
	}
	feePaise, err := repository.INRStringToPaise(t.FeeINRText)
	if err != nil {
		return calculator.LedgerEntry{}, err
	}

	var typ calculator.LedgerEntryType
	switch t.Kind {
	case "BUY":
		typ = calculator.LedgerEntryBuy
	case "SELL":
		typ = calculator.LedgerEntrySell
	default:
		return calculator.LedgerEntry{}, errInvalidLedger("kind")
	}

	return calculator.LedgerEntry{
		ID:            t.EntryID,
		UserID:        userID,
		Type:          typ,
		Asset:         t.Asset,
		Source:        t.Source,
		Amount:        qty,
		ValueINRPaise: valuePaise,
		FeeINRPaise:   feePaise,
		Timestamp:     t.OccurredAt.UTC(),
	}, nil
}

type invalidLedgerErr string

func (e invalidLedgerErr) Error() string { return "invalid ledger " + string(e) }

func errInvalidLedger(field string) error { return invalidLedgerErr(field) }

type userState struct {
	Realized  []realizedRow
	OpenLots  []openLotRow
	Unmatched []unmatchedRow
	Summary   []summaryRow
}

func snapshotUserState(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID string) userState {
	t.Helper()
	return userState{
		Realized:  listRealized(t, ctx, pool, userID),
		OpenLots:  listOpenLots(t, ctx, pool, userID),
		Unmatched: listUnmatched(t, ctx, pool, userID),
		Summary:   listSummary(t, ctx, pool, userID),
	}
}

func listRealized(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID string) []realizedRow {
	t.Helper()
	rows, err := pool.Query(ctx, `
		SELECT asset, sell_entry_id, buy_entry_id, matched_qty::text,
		       proceeds_paise, cost_paise, fee_paise, profit_paise,
		       tax_paise, tds_paise, sell_occurred_at, buy_occurred_at
		FROM realized_gains
		WHERE user_id = $1
		ORDER BY sell_occurred_at ASC, sell_entry_id ASC, buy_entry_id ASC
	`, userID)
	if err != nil {
		t.Fatalf("query realized_gains: %v", err)
	}
	defer rows.Close()
	var out []realizedRow
	for rows.Next() {
		var r realizedRow
		if err := rows.Scan(
			&r.Asset, &r.SellEntryID, &r.BuyEntryID, &r.MatchedQtyText,
			&r.ProceedsPaise, &r.CostPaise, &r.FeePaise, &r.ProfitPaise,
			&r.TaxPaise, &r.TDSPaise, &r.SellOccurredAt, &r.BuyOccurredAt,
		); err != nil {
			t.Fatalf("scan realized_gains: %v", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows realized_gains: %v", err)
	}
	return out
}

func listOpenLots(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID string) []openLotRow {
	t.Helper()
	rows, err := pool.Query(ctx, `
		SELECT buy_entry_id, asset, lot_source, buy_occurred_at,
		       qty_remaining::text, cost_remaining_paise
		FROM tax_open_lots
		WHERE user_id = $1
		ORDER BY asset ASC, lot_source ASC, buy_occurred_at ASC, buy_entry_id ASC
	`, userID)
	if err != nil {
		t.Fatalf("query tax_open_lots: %v", err)
	}
	defer rows.Close()
	var out []openLotRow
	for rows.Next() {
		var r openLotRow
		if err := rows.Scan(
			&r.BuyEntryID, &r.Asset, &r.LotSource, &r.BuyOccurredAt,
			&r.QtyRemainingText, &r.CostRemainingPaise,
		); err != nil {
			t.Fatalf("scan tax_open_lots: %v", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows tax_open_lots: %v", err)
	}
	return out
}

func listUnmatched(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID string) []unmatchedRow {
	t.Helper()
	rows, err := pool.Query(ctx, `
		SELECT asset, sell_entry_id, occurred_at, qty::text,
		       proceeds_paise, fee_paise
		FROM tax_unmatched_sells
		WHERE user_id = $1
		ORDER BY occurred_at ASC, sell_entry_id ASC
	`, userID)
	if err != nil {
		t.Fatalf("query tax_unmatched_sells: %v", err)
	}
	defer rows.Close()
	var out []unmatchedRow
	for rows.Next() {
		var r unmatchedRow
		if err := rows.Scan(
			&r.Asset, &r.SellEntryID, &r.OccurredAt, &r.QtyText,
			&r.ProceedsPaise, &r.FeePaise,
		); err != nil {
			t.Fatalf("scan tax_unmatched_sells: %v", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows tax_unmatched_sells: %v", err)
	}
	return out
}

func listSummary(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID string) []summaryRow {
	t.Helper()
	rows, err := pool.Query(ctx, `
		SELECT period_type, period_start::timestamptz,
		       total_proceeds_paise, total_profit_paise,
		       total_tax_paise, total_tds_paise
		FROM tax_summary
		WHERE user_id = $1
		ORDER BY period_type ASC, period_start ASC
	`, userID)
	if err != nil {
		t.Fatalf("query tax_summary: %v", err)
	}
	defer rows.Close()
	var out []summaryRow
	for rows.Next() {
		var r summaryRow
		if err := rows.Scan(
			&r.PeriodType, &r.PeriodStart,
			&r.ProceedsPaise, &r.ProfitPaise, &r.TaxPaise, &r.TDSPaise,
		); err != nil {
			t.Fatalf("scan tax_summary: %v", err)
		}
		r.PeriodStart = r.PeriodStart.UTC()
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows tax_summary: %v", err)
	}
	return out
}

func assertStateEqual(t *testing.T, got, want userState) {
	t.Helper()
	if diff := cmpJSON(got, want); diff != "" {
		t.Fatalf("state mismatch:\n%s", diff)
	}
}

func cmpJSON(a, b any) string {
	ab, _ := json.MarshalIndent(a, "", "  ")
	bb, _ := json.MarshalIndent(b, "", "  ")
	if string(ab) == string(bb) {
		return ""
	}
	return "got:\n" + string(ab) + "\n\nwant:\n" + string(bb)
}


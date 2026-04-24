//go:build integration

package handler

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/rules"
	"github.com/ashutoshkumar/crypto-app/shared/db"
	"github.com/google/uuid"
)

func TestRecompute_SpendPreservesTransactionTypeForScheduleVDA(t *testing.T) {
	t.Parallel()

	dsn := os.Getenv("TAX_SERVICE_INTEGRATION_DB_URL")
	if dsn == "" {
		t.Skip("TAX_SERVICE_INTEGRATION_DB_URL not set")
	}

	ctx := context.Background()
	pool, err := db.NewPostgresPool(ctx, dsn)
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	repo := repository.NewPostgresTaxRepository(pool)
	ruleEngine := rules.NewIndiaVDARules(rules.DefaultTDSPolicy())
	h := NewTaxHandler(repo, ruleEngine)

	userID := "spend-u-" + uuid.NewString()
	buyRef := "spend-buy-" + uuid.NewString()
	spendRef := "spend-sell-" + uuid.NewString()
	now := time.Now().UTC()

	// BUY group: INR outflow + BTC inflow, transaction_type=BUY.
	_, err = pool.Exec(ctx, `
		INSERT INTO ledger_entries (
			id, user_id, entry_type, asset, amount, value_in_inr,
			reference_id, group_id, occurred_at, created_at,
			source, counterparty, metadata
		) VALUES
			($1, $2, 'OUTFLOW', 'INR', 100::numeric, 100::numeric, $3, $3, $5, $6, 'test', '', '{"transaction_type":"BUY"}'::jsonb),
			($4, $2, 'INFLOW',  'BTC', 1::numeric,   100::numeric, $3, $3, $5, $6, 'test', '', '{"transaction_type":"BUY"}'::jsonb)
	`, uuid.New(), userID, buyRef, uuid.New(), now.Add(-2*time.Hour), now)
	if err != nil {
		t.Fatalf("insert buy ledger entries: %v", err)
	}

	// SPEND group: INR inflow + BTC outflow, transaction_type=SPEND.
	_, err = pool.Exec(ctx, `
		INSERT INTO ledger_entries (
			id, user_id, entry_type, asset, amount, value_in_inr,
			reference_id, group_id, occurred_at, created_at,
			source, counterparty, metadata
		) VALUES
			($1, $2, 'INFLOW',  'INR', 150::numeric, 150::numeric, $3, $3, $5, $6, 'test', '', '{"transaction_type":"SPEND"}'::jsonb),
			($4, $2, 'OUTFLOW', 'BTC', 1::numeric,   150::numeric, $3, $3, $5, $6, 'test', '', '{"transaction_type":"SPEND"}'::jsonb)
	`, uuid.New(), userID, spendRef, uuid.New(), now.Add(-1*time.Hour), now)
	if err != nil {
		t.Fatalf("insert spend ledger entries: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM ledger_entries WHERE user_id = $1 AND reference_id IN ($2, $3)`, userID, buyRef, spendRef)
		_, _ = pool.Exec(ctx, `DELETE FROM realized_gains WHERE user_id = $1`, userID)
		_, _ = pool.Exec(ctx, `DELETE FROM tax_open_lots WHERE user_id = $1`, userID)
		_, _ = pool.Exec(ctx, `DELETE FROM tax_unmatched_sells WHERE user_id = $1`, userID)
		_, _ = pool.Exec(ctx, `DELETE FROM tax_income_events WHERE user_id = $1`, userID)
		_, _ = pool.Exec(ctx, `DELETE FROM tax_summary WHERE user_id = $1`, userID)
	})

	if _, _, err := h.RecomputeUserInternal(ctx, userID); err != nil {
		t.Fatalf("recompute: %v", err)
	}

	rows, err := repo.ListScheduleVDAInRange(ctx, userID, now.Add(-24*time.Hour), now.Add(24*time.Hour), 10)
	if err != nil {
		t.Fatalf("ListScheduleVDAInRange: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("schedule vda rows = %d, want 1", len(rows))
	}
	if got, want := rows[0].SellEntryID, spendRef; got != want {
		t.Fatalf("sell_entry_id = %q, want %q", got, want)
	}
	if got, want := rows[0].SellTransactionType, "SPEND"; got != want {
		t.Fatalf("sell_transaction_type = %q, want %q", got, want)
	}
}


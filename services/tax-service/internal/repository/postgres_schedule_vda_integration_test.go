//go:build integration

package repository_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/shared/db"
	"github.com/google/uuid"
)

func TestListScheduleVDAInRange_PopulatesAuditFieldsFromLedgerMetadata(t *testing.T) {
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

	suffix := fmt.Sprintf("%d", time.Now().UTC().UnixNano())
	userID := "sched-vda-u-" + suffix
	sellID := "sched-vda-sell-" + suffix
	buyID := "sched-vda-buy-" + suffix

	buyOccurredAt := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	sellOccurredAt := time.Date(2026, time.April, 24, 0, 0, 0, 0, time.UTC)

	buyOrderID := "ord-buy-" + suffix
	sellOrderID := "ord-sell-" + suffix
	buyTradeID := "trade-buy-" + suffix
	sellTradeID := "trade-sell-" + suffix

	buyMeta, err := json.Marshal(map[string]any{
		"transaction_type": "BUY",
		"order_id":         buyOrderID,
		"trade_id":         buyTradeID,
	})
	if err != nil {
		t.Fatalf("marshal buy metadata: %v", err)
	}
	sellMeta, err := json.Marshal(map[string]any{
		"transaction_type": "SELL",
		"order_id":         sellOrderID,
		"trade_id":         sellTradeID,
	})
	if err != nil {
		t.Fatalf("marshal sell metadata: %v", err)
	}

	// Insert minimal ledger entries used by the Schedule VDA query to look up
	// metadata/source/counterparty/group_id by (user_id, reference_id).
	_, err = pool.Exec(ctx, `
		INSERT INTO ledger_entries (
			id, user_id, entry_type, asset, amount, value_in_inr,
			reference_id, group_id, occurred_at, created_at,
			source, counterparty, metadata
		) VALUES
			($1, $2, 'INFLOW',  $3, 1::numeric, 100::numeric, $4, $5, $6, $7, $8, $9, $10::jsonb),
			($11, $2, 'OUTFLOW', $3, 1::numeric, 150::numeric, $12, $13, $14, $15, $16, $17, $18::jsonb)
	`, uuid.New(), userID, "BTC", buyID, "grp-buy-"+suffix, buyOccurredAt, time.Now().UTC(), "binance", "wallet-b", string(buyMeta),
		uuid.New(), sellID, "grp-sell-"+suffix, sellOccurredAt, time.Now().UTC(), "binance", "wallet-a", string(sellMeta),
	)
	if err != nil {
		t.Fatalf("insert ledger entries: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM ledger_entries WHERE user_id = $1 AND reference_id IN ($2, $3)`, userID, buyID, sellID)
	})

	// Insert the realized_gains row driving the Schedule VDA export.
	_, err = pool.Exec(ctx, `
		INSERT INTO realized_gains (
			id, user_id, asset, sell_entry_id, buy_entry_id,
			matched_qty, proceeds_paise, cost_paise, fee_paise, profit_paise,
			sell_occurred_at, buy_occurred_at, tax_paise, tds_paise, created_at
		) VALUES ($1, $2, $3, $4, $5, $6::numeric, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`, uuid.New(), userID, "BTC", sellID, buyID, "0.1", int64(100_00), int64(80_00), int64(1_00), int64(20_00),
		sellOccurredAt, buyOccurredAt, int64(6_00), int64(1_00), time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("insert realized gain: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM realized_gains WHERE user_id = $1 AND sell_entry_id = $2 AND buy_entry_id = $3`, userID, sellID, buyID)
	})

	// Insert an actual TDS deduction for reconciliation.
	_, err = pool.Exec(ctx, `
		INSERT INTO tax_tds_deductions (
			id, user_id, sell_entry_id, tds_paise, deducted_at, source, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, uuid.New(), userID, sellID, int64(2_00), time.Now().UTC(), "bank", time.Now().UTC())
	if err != nil {
		t.Fatalf("insert tds deduction: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM tax_tds_deductions WHERE user_id = $1 AND sell_entry_id = $2`, userID, sellID)
	})

	from := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2027, time.April, 1, 0, 0, 0, 0, time.UTC)

	rows, err := repo.ListScheduleVDAInRange(ctx, userID, from, to, 100)
	if err != nil {
		t.Fatalf("ListScheduleVDAInRange: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}

	r := rows[0]
	if got, want := r.SellOrderID, sellOrderID; got != want {
		t.Fatalf("sell_order_id = %q, want %q", got, want)
	}
	if got, want := r.BuyOrderID, buyOrderID; got != want {
		t.Fatalf("buy_order_id = %q, want %q", got, want)
	}
	if got, want := r.SellTradeID, sellTradeID; got != want {
		t.Fatalf("sell_trade_id = %q, want %q", got, want)
	}
	if got, want := r.BuyTradeID, buyTradeID; got != want {
		t.Fatalf("buy_trade_id = %q, want %q", got, want)
	}
	if got, want := r.SellTransactionType, "SELL"; got != want {
		t.Fatalf("sell_transaction_type = %q, want %q", got, want)
	}
	if got, want := r.BuyTransactionType, "BUY"; got != want {
		t.Fatalf("buy_transaction_type = %q, want %q", got, want)
	}
	if r.ActualTDSPaise == nil {
		t.Fatalf("expected actual tds to be populated")
	}
	if got, want := *r.ActualTDSPaise, int64(2_00); got != want {
		t.Fatalf("actual_tds_paise = %d, want %d", got, want)
	}
}


package handler

import (
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/repository/ledgersql"
	"github.com/jackc/pgx/v5/pgtype"
)

func mustNumeric(t *testing.T, value string) pgtype.Numeric {
	t.Helper()
	var n pgtype.Numeric
	if err := n.Scan(value); err != nil {
		t.Fatalf("scan numeric %q: %v", value, err)
	}
	return n
}

func TestBuildBooksEntriesAndSummary(t *testing.T) {
	now := time.Date(2026, time.April, 24, 12, 0, 0, 0, time.UTC)

	items := []ledgersql.LedgerEntry{
		{
			ID:          pgtype.UUID{Bytes: [16]byte{1}, Valid: true},
			EntryType:   "INFLOW",
			Asset:       "INR",
			Amount:      mustNumeric(t, "1000.00"),
			ValueInInr:  mustNumeric(t, "1000.00"),
			ReferenceID: "sell-1",
			GroupID:     "grp-1",
			OccurredAt:  pgtype.Timestamptz{Time: now, Valid: true},
			CreatedAt:   pgtype.Timestamptz{Time: now, Valid: true},
			Description: pgtype.Text{String: "Sell proceeds", Valid: true},
			Source:      pgtype.Text{String: "binance", Valid: true},
			Metadata:    []byte(`{"transaction_type":"SELL"}`),
		},
		{
			ID:          pgtype.UUID{Bytes: [16]byte{2}, Valid: true},
			EntryType:   "OUTFLOW",
			Asset:       "BTC",
			Amount:      mustNumeric(t, "0.01"),
			ValueInInr:  mustNumeric(t, "900.00"),
			ReferenceID: "sell-1",
			GroupID:     "grp-1",
			OccurredAt:  pgtype.Timestamptz{Time: now, Valid: true},
			CreatedAt:   pgtype.Timestamptz{Time: now, Valid: true},
		},
		{
			ID:          pgtype.UUID{Bytes: [16]byte{3}, Valid: true},
			EntryType:   "FEE",
			Asset:       "BTC",
			Amount:      mustNumeric(t, "0.0001"),
			ValueInInr:  mustNumeric(t, "25.00"),
			ReferenceID: "sell-1",
			GroupID:     "grp-1",
			OccurredAt:  pgtype.Timestamptz{Time: now, Valid: true},
			CreatedAt:   pgtype.Timestamptz{Time: now, Valid: true},
		},
	}

	entries, err := buildBooksEntries(items, "")
	if err != nil {
		t.Fatalf("build books entries: %v", err)
	}
	if got, want := len(entries), 3; got != want {
		t.Fatalf("entry count = %d, want %d", got, want)
	}

	summary := buildBooksSummary(entries)

	if got, want := summary[string(booksCategoryCash)].InflowsInINR, float32(1000); got != want {
		t.Fatalf("cash inflows = %v, want %v", got, want)
	}
	if got, want := summary[string(booksCategoryCash)].NetInINR, float32(1000); got != want {
		t.Fatalf("cash net = %v, want %v", got, want)
	}
	if got, want := summary[string(booksCategoryAsset)].OutflowsInINR, float32(900); got != want {
		t.Fatalf("asset outflows = %v, want %v", got, want)
	}
	if got, want := summary[string(booksCategoryExpense)].OutflowsInINR, float32(25); got != want {
		t.Fatalf("expense outflows = %v, want %v", got, want)
	}
	if got, want := entries[0].Source, "binance"; got != want {
		t.Fatalf("source = %q, want %q", got, want)
	}
	if got, want := entries[0].TransactionType, "SELL"; got != want {
		t.Fatalf("transaction type = %q, want %q", got, want)
	}
	if got, want := string(entries[0].Metadata), `{"transaction_type":"SELL"}`; got != want {
		t.Fatalf("metadata = %s, want %s", got, want)
	}
}

func TestBuildBooksEntriesCategoryFilter(t *testing.T) {
	now := time.Date(2026, time.April, 24, 12, 0, 0, 0, time.UTC)
	items := []ledgersql.LedgerEntry{
		{
			ID:          pgtype.UUID{Bytes: [16]byte{1}, Valid: true},
			EntryType:   "INFLOW",
			Asset:       "INR",
			Amount:      mustNumeric(t, "1000.00"),
			ValueInInr:  mustNumeric(t, "1000.00"),
			ReferenceID: "ref-1",
			GroupID:     "grp-1",
			OccurredAt:  pgtype.Timestamptz{Time: now, Valid: true},
			CreatedAt:   pgtype.Timestamptz{Time: now, Valid: true},
		},
		{
			ID:          pgtype.UUID{Bytes: [16]byte{2}, Valid: true},
			EntryType:   "FEE",
			Asset:       "BTC",
			Amount:      mustNumeric(t, "0.0001"),
			ValueInInr:  mustNumeric(t, "25.00"),
			ReferenceID: "ref-1",
			GroupID:     "grp-1",
			OccurredAt:  pgtype.Timestamptz{Time: now, Valid: true},
			CreatedAt:   pgtype.Timestamptz{Time: now, Valid: true},
		},
	}

	entries, err := buildBooksEntries(items, "expense")
	if err != nil {
		t.Fatalf("build books entries with filter: %v", err)
	}
	if got, want := len(entries), 1; got != want {
		t.Fatalf("filtered count = %d, want %d", got, want)
	}
	if got, want := entries[0].Category, "expense"; got != want {
		t.Fatalf("filtered category = %q, want %q", got, want)
	}
}

func TestBuildBooksPeriods_MonthBucket(t *testing.T) {
	entries := []BooksEntry{
		{
			Category:   "cash",
			Direction:  "inflow",
			ValueInINR: float32Ptr(100),
			OccurredAt: time.Date(2026, time.April, 24, 10, 0, 0, 0, time.UTC),
		},
		{
			Category:   "expense",
			Direction:  "outflow",
			ValueInINR: float32Ptr(25),
			OccurredAt: time.Date(2026, time.April, 10, 10, 0, 0, 0, time.UTC),
		},
		{
			Category:   "cash",
			Direction:  "outflow",
			ValueInINR: float32Ptr(60),
			OccurredAt: time.Date(2026, time.May, 1, 9, 0, 0, 0, time.UTC),
		},
	}

	periods := buildBooksPeriods(entries, "month")
	if got, want := len(periods), 2; got != want {
		t.Fatalf("period count = %d, want %d", got, want)
	}
	if got, want := periods[0].Start, "2026-05-01T00:00:00Z"; got != want {
		t.Fatalf("latest period start = %s, want %s", got, want)
	}
	if got, want := periods[1].Categories["cash"].InflowsInINR, float32(100); got != want {
		t.Fatalf("april cash inflows = %v, want %v", got, want)
	}
	if got, want := periods[1].Categories["expense"].OutflowsInINR, float32(25); got != want {
		t.Fatalf("april expense outflows = %v, want %v", got, want)
	}
}

func TestBuildBooksSummary_ClassifiesIncomeAndTransfer(t *testing.T) {
	now := time.Date(2026, time.April, 24, 12, 0, 0, 0, time.UTC)
	items := []ledgersql.LedgerEntry{
		{
			ID:          pgtype.UUID{Bytes: [16]byte{1}, Valid: true},
			EntryType:   "INFLOW",
			Asset:       "ETH",
			Amount:      mustNumeric(t, "1.5"),
			ValueInInr:  mustNumeric(t, "2500.00"),
			ReferenceID: "airdrop-1",
			GroupID:     "grp-airdrop",
			OccurredAt:  pgtype.Timestamptz{Time: now, Valid: true},
			CreatedAt:   pgtype.Timestamptz{Time: now, Valid: true},
			Metadata:    []byte(`{"transaction_type":"AIRDROP"}`),
		},
		{
			ID:          pgtype.UUID{Bytes: [16]byte{2}, Valid: true},
			EntryType:   "OUTFLOW",
			Asset:       "BTC",
			Amount:      mustNumeric(t, "0.1"),
			ValueInInr:  mustNumeric(t, "100000.00"),
			ReferenceID: "xfer-1",
			GroupID:     "grp-xfer",
			OccurredAt:  pgtype.Timestamptz{Time: now, Valid: true},
			CreatedAt:   pgtype.Timestamptz{Time: now, Valid: true},
			Metadata:    []byte(`{"transaction_type":"TRANSFER"}`),
		},
	}

	entries, err := buildBooksEntries(items, "")
	if err != nil {
		t.Fatalf("build books entries: %v", err)
	}
	summary := buildBooksSummary(entries)
	if got, want := summary["income"].InflowsInINR, float32(2500); got != want {
		t.Fatalf("income inflows = %v, want %v", got, want)
	}
	if got, want := summary["transfer"].OutflowsInINR, float32(100000); got != want {
		t.Fatalf("transfer outflows = %v, want %v", got, want)
	}
}

func TestBuildBooksRealizedSummary(t *testing.T) {
	entries := []BooksEntry{
		{Category: "cash", Direction: "outflow", ValueInINR: float32Ptr(500), TransactionType: "BUY"},
		{Category: "cash", Direction: "inflow", ValueInINR: float32Ptr(800), TransactionType: "SELL"},
		{Category: "cash", Direction: "inflow", ValueInINR: float32Ptr(50), TransactionType: "SPEND"},
		{Category: "income", Direction: "inflow", ValueInINR: float32Ptr(100), TransactionType: "AIRDROP"},
		{Category: "expense", Direction: "outflow", ValueInINR: float32Ptr(25), TransactionType: "SELL"},
	}

	summary := buildBooksRealizedSummary(entries)
	if got, want := summary.Kind, "cash_proxy"; got != want {
		t.Fatalf("kind = %q, want %q", got, want)
	}
	if got, want := summary.BuySpendInINR, float32(500); got != want {
		t.Fatalf("buy spend = %v, want %v", got, want)
	}
	if got, want := summary.SellProceedsInINR, float32(800); got != want {
		t.Fatalf("sell proceeds = %v, want %v", got, want)
	}
	if got, want := summary.SpendProceedsInINR, float32(50); got != want {
		t.Fatalf("spend proceeds = %v, want %v", got, want)
	}
	if got, want := summary.RewardIncomeInINR, float32(100); got != want {
		t.Fatalf("reward income = %v, want %v", got, want)
	}
	if got, want := summary.FeeSpendInINR, float32(25); got != want {
		t.Fatalf("fee spend = %v, want %v", got, want)
	}
	if got, want := summary.NetRealizedCashInINR, float32(425); got != want {
		t.Fatalf("net realized cash = %v, want %v", got, want)
	}
}

func TestBuildBooksSummaryCards_TransfersDoNotDistortCashCards(t *testing.T) {
	summary := map[string]BooksSummaryTotals{
		"asset": {
			OutflowsInINR: 900,
			NetInINR:      -900,
			Count:         1,
		},
		"cash": {
			InflowsInINR:  1000,
			OutflowsInINR: 400,
			NetInINR:      600,
			Count:         2,
		},
		"expense": {
			OutflowsInINR: 25,
			NetInINR:      -25,
			Count:         1,
		},
		"income": {
			InflowsInINR: 100,
			NetInINR:     100,
			Count:        1,
		},
		"transfer": {
			InflowsInINR:  700,
			OutflowsInINR: 300,
			NetInINR:      400,
			Count:         2,
		},
	}

	realized := BooksRealizedSummary{
		BuySpendInINR:        500,
		SellProceedsInINR:    800,
		SpendProceedsInINR:   50,
		RewardIncomeInINR:    100,
		FeeSpendInINR:        25,
		NetRealizedCashInINR: 675,
	}
	cards := buildBooksSummaryCards(summary, realized)
	if got, want := cards.CashInInINR, float32(1000); got != want {
		t.Fatalf("cash in card = %v, want %v", got, want)
	}
	if got, want := cards.CashOutInINR, float32(400); got != want {
		t.Fatalf("cash out card = %v, want %v", got, want)
	}
	if got, want := cards.InternalTransfersInINR, float32(700); got != want {
		t.Fatalf("transfer in card = %v, want %v", got, want)
	}
	if got, want := cards.InternalTransfersOutINR, float32(300); got != want {
		t.Fatalf("transfer out card = %v, want %v", got, want)
	}
	if got, want := cards.NetCashInINR, float32(600); got != want {
		t.Fatalf("net cash card = %v, want %v", got, want)
	}
	if got, want := cards.FeesPaidInINR, float32(25); got != want {
		t.Fatalf("fees card = %v, want %v", got, want)
	}
	if got, want := cards.RewardIncomeInINR, float32(100); got != want {
		t.Fatalf("reward income card = %v, want %v", got, want)
	}
	if got, want := cards.NetRealizedCashInINR, float32(675); got != want {
		t.Fatalf("net realized cash card = %v, want %v", got, want)
	}
	if got, want := cards.RealizedProfitInINR, float32(350); got != want {
		t.Fatalf("realized profit card = %v, want %v", got, want)
	}
}

func TestFilterBooksEntries_ByAssetAndSource(t *testing.T) {
	entries := []BooksEntry{
		{Asset: "BTC", Source: "binance"},
		{Asset: "ETH", Source: "binance"},
		{Asset: "BTC", Source: "wazirx"},
	}

	byAsset := filterBooksEntries(entries, booksFilters{asset: "BTC"})
	if got, want := len(byAsset), 2; got != want {
		t.Fatalf("asset filtered count = %d, want %d", got, want)
	}

	bySource := filterBooksEntries(entries, booksFilters{source: "binance"})
	if got, want := len(bySource), 2; got != want {
		t.Fatalf("source filtered count = %d, want %d", got, want)
	}

	byBoth := filterBooksEntries(entries, booksFilters{asset: "BTC", source: "binance"})
	if got, want := len(byBoth), 1; got != want {
		t.Fatalf("asset+source filtered count = %d, want %d", got, want)
	}
}

func TestBuildBooksEntries_ClassifiesInrTransferOutsideCash(t *testing.T) {
	now := time.Date(2026, time.April, 24, 12, 0, 0, 0, time.UTC)
	items := []ledgersql.LedgerEntry{
		{
			ID:          pgtype.UUID{Bytes: [16]byte{1}, Valid: true},
			EntryType:   "INFLOW",
			Asset:       "INR",
			Amount:      mustNumeric(t, "1500.00"),
			ValueInInr:  mustNumeric(t, "1500.00"),
			ReferenceID: "xfer-inr-1",
			GroupID:     "grp-xfer-inr",
			OccurredAt:  pgtype.Timestamptz{Time: now, Valid: true},
			CreatedAt:   pgtype.Timestamptz{Time: now, Valid: true},
			Metadata:    []byte(`{"transaction_type":"TRANSFER"}`),
		},
	}

	entries, err := buildBooksEntries(items, "")
	if err != nil {
		t.Fatalf("build books entries: %v", err)
	}
	if got, want := len(entries), 1; got != want {
		t.Fatalf("entry count = %d, want %d", got, want)
	}
	if got, want := entries[0].Category, "transfer"; got != want {
		t.Fatalf("category = %q, want %q", got, want)
	}

	summary := buildBooksSummary(entries)
	if got := summary["cash"].InflowsInINR; got != 0 {
		t.Fatalf("cash inflows = %v, want 0", got)
	}
	if got, want := summary["transfer"].InflowsInINR, float32(1500); got != want {
		t.Fatalf("transfer inflows = %v, want %v", got, want)
	}
}

func float32Ptr(v float32) *float32 {
	return &v
}

package calculator

import (
	"math/big"
	"testing"
	"time"
)

func mustRat(t *testing.T, s string) *big.Rat {
	t.Helper()
	r, err := ParseQuantity(s)
	if err != nil {
		t.Fatalf("ParseQuantity(%q): %v", s, err)
	}
	return r
}

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	ts, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatalf("time.Parse(%q): %v", s, err)
	}
	return ts
}

func TestFIFO_PartialSell_MultipleBuys(t *testing.T) {
	engine := NewFIFOEngine()

	userID := "u1"
	asset := "BTC"

	entries := []LedgerEntry{
		{
			ID:            "b1",
			UserID:        userID,
			Type:          LedgerEntryBuy,
			Asset:         asset,
			Amount:        mustRat(t, "1"),
			ValueINRPaise: 20000 * 100,
			Timestamp:     mustTime(t, "2026-01-01T00:00:00Z"),
		},
		{
			ID:            "b2",
			UserID:        userID,
			Type:          LedgerEntryBuy,
			Asset:         asset,
			Amount:        mustRat(t, "1"),
			ValueINRPaise: 25000 * 100,
			Timestamp:     mustTime(t, "2026-01-02T00:00:00Z"),
		},
		{
			ID:            "s1",
			UserID:        userID,
			Type:          LedgerEntrySell,
			Asset:         asset,
			Amount:        mustRat(t, "1.5"),
			ValueINRPaise: 30000 * 100 * 15 / 10, // 1.5 * 30k
			FeeINRPaise:   0,
			Timestamp:     mustTime(t, "2026-01-03T00:00:00Z"),
		},
	}

	matches, unmatched, err := engine.ApplyEntries(entries)
	if err != nil {
		t.Fatalf("ApplyEntries: %v", err)
	}
	if len(unmatched) != 0 {
		t.Fatalf("expected no unmatched sells; got %d", len(unmatched))
	}
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches; got %d", len(matches))
	}

	// Match 1: 1 BTC from b1.
	if matches[0].BuyEntryID != "b1" || matches[0].SellEntryID != "s1" {
		t.Fatalf("unexpected ids: %+v", matches[0])
	}
	if matches[0].Quantity.Cmp(mustRat(t, "1")) != 0 {
		t.Fatalf("unexpected qty: %s", matches[0].Quantity.RatString())
	}
	if matches[0].ProceedsINRPaise != 30000*100 {
		t.Fatalf("unexpected proceeds: %d", matches[0].ProceedsINRPaise)
	}
	if matches[0].CostINRPaise != 20000*100 {
		t.Fatalf("unexpected cost: %d", matches[0].CostINRPaise)
	}
	if matches[0].ProfitINRPaise != 10000*100 {
		t.Fatalf("unexpected profit: %d", matches[0].ProfitINRPaise)
	}

	// Match 2: 0.5 BTC from b2.
	if matches[1].BuyEntryID != "b2" {
		t.Fatalf("unexpected buy id: %+v", matches[1])
	}
	if matches[1].Quantity.Cmp(mustRat(t, "0.5")) != 0 {
		t.Fatalf("unexpected qty: %s", matches[1].Quantity.RatString())
	}
	if matches[1].ProceedsINRPaise != 15000*100 {
		t.Fatalf("unexpected proceeds: %d", matches[1].ProceedsINRPaise)
	}
	if matches[1].CostINRPaise != 12500*100 {
		t.Fatalf("unexpected cost: %d", matches[1].CostINRPaise)
	}
	if matches[1].ProfitINRPaise != 2500*100 {
		t.Fatalf("unexpected profit: %d", matches[1].ProfitINRPaise)
	}
}

func TestFIFO_SellWithoutBuy_IsUnmatched(t *testing.T) {
	engine := NewFIFOEngine()
	entry := LedgerEntry{
		ID:            "s1",
		UserID:        "u1",
		Type:          LedgerEntrySell,
		Asset:         "BTC",
		Amount:        mustRat(t, "0.1"),
		ValueINRPaise: 300000 * 100,
		FeeINRPaise:   100 * 100,
		Timestamp:     mustTime(t, "2026-01-03T00:00:00Z"),
	}

	matches, unmatched, err := engine.ApplyEntry(entry)
	if err != nil {
		t.Fatalf("ApplyEntry: %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("expected 0 matches; got %d", len(matches))
	}
	if len(unmatched) != 1 {
		t.Fatalf("expected 1 unmatched; got %d", len(unmatched))
	}
	if unmatched[0].Quantity.Cmp(mustRat(t, "0.1")) != 0 {
		t.Fatalf("unexpected qty: %s", unmatched[0].Quantity.RatString())
	}
	if unmatched[0].ProceedsINRPaise != 300000*100 {
		t.Fatalf("unexpected proceeds: %d", unmatched[0].ProceedsINRPaise)
	}
	if unmatched[0].FeeINRPaise != 100*100 {
		t.Fatalf("unexpected fee: %d", unmatched[0].FeeINRPaise)
	}
}

func TestFIFO_OutOfOrderEntries_DeterministicByTimestampAndID(t *testing.T) {
	engine := NewFIFOEngine()

	entries := []LedgerEntry{
		{
			ID:            "s2",
			UserID:        "u1",
			Type:          LedgerEntrySell,
			Asset:         "BTC",
			Amount:        mustRat(t, "1"),
			ValueINRPaise: 30000 * 100,
			Timestamp:     mustTime(t, "2026-01-03T00:00:00Z"),
		},
		{
			ID:            "b1",
			UserID:        "u1",
			Type:          LedgerEntryBuy,
			Asset:         "BTC",
			Amount:        mustRat(t, "1"),
			ValueINRPaise: 20000 * 100,
			Timestamp:     mustTime(t, "2026-01-01T00:00:00Z"),
		},
	}

	matches, unmatched, err := engine.ApplyEntries(entries)
	if err != nil {
		t.Fatalf("ApplyEntries: %v", err)
	}
	if len(unmatched) != 0 {
		t.Fatalf("expected no unmatched; got %d", len(unmatched))
	}
	if len(matches) != 1 {
		t.Fatalf("expected 1 match; got %d", len(matches))
	}
	if matches[0].ProfitINRPaise != 10000*100 {
		t.Fatalf("unexpected profit: %d", matches[0].ProfitINRPaise)
	}
}

func TestFIFO_FeeAllocatedAcrossLots(t *testing.T) {
	engine := NewFIFOEngine()

	entries := []LedgerEntry{
		{
			ID:            "b1",
			UserID:        "u1",
			Type:          LedgerEntryBuy,
			Asset:         "BTC",
			Amount:        mustRat(t, "1"),
			ValueINRPaise: 20000 * 100,
			Timestamp:     mustTime(t, "2026-01-01T00:00:00Z"),
		},
		{
			ID:            "b2",
			UserID:        "u1",
			Type:          LedgerEntryBuy,
			Asset:         "BTC",
			Amount:        mustRat(t, "1"),
			ValueINRPaise: 25000 * 100,
			Timestamp:     mustTime(t, "2026-01-02T00:00:00Z"),
		},
		{
			ID:            "s1",
			UserID:        "u1",
			Type:          LedgerEntrySell,
			Asset:         "BTC",
			Amount:        mustRat(t, "1.5"),
			ValueINRPaise: 45000 * 100,
			FeeINRPaise:   150 * 100, // total fee
			Timestamp:     mustTime(t, "2026-01-03T00:00:00Z"),
		},
	}

	matches, unmatched, err := engine.ApplyEntries(entries)
	if err != nil {
		t.Fatalf("ApplyEntries: %v", err)
	}
	if len(unmatched) != 0 {
		t.Fatalf("expected no unmatched; got %d", len(unmatched))
	}
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches; got %d", len(matches))
	}

	// Fee allocation should sum exactly to total fee.
	totalFee := matches[0].FeeINRPaise + matches[1].FeeINRPaise
	if totalFee != 150*100 {
		t.Fatalf("fee did not sum: %d", totalFee)
	}
}


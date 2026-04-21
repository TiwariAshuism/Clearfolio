package consumer

import (
	"testing"
	"time"
)

func TestPayloadToLedgerEntry_BuyAddsFeeToCostBasis(t *testing.T) {
	value := int64(100_00)
	fee := int64(5_00)
	p := LedgerUpdatedPayload{
		ID:           "tx1",
		UserID:       "u1",
		Type:         "BUY",
		Asset:        "BTC",
		Amount:       "0.1",
		ValueINRPaise: &value,
		FeeINRPaise:   &fee,
		Timestamp:    mustTime(t, "2026-01-01T00:00:00Z"),
	}

	e, err := payloadToLedgerEntry(p)
	if err != nil {
		t.Fatalf("payloadToLedgerEntry: %v", err)
	}
	if e.ValueINRPaise != 105_00 {
		t.Fatalf("expected buy cost basis 10500 paise, got %d", e.ValueINRPaise)
	}
	if e.FeeINRPaise != 0 {
		t.Fatalf("expected fee moved into cost basis, got %d", e.FeeINRPaise)
	}
}

func mustTime(t *testing.T, s string) (ts time.Time) {
	t.Helper()
	tt, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatalf("time.Parse: %v", err)
	}
	return tt
}


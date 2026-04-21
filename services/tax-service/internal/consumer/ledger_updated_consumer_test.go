package consumer

import (
	"testing"
	"time"
)

func TestPayloadToLedgerEntry_BuyKeepsFeeSeparate(t *testing.T) {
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
	if e.ValueINRPaise != 100_00 {
		t.Fatalf("expected buy value 10000 paise, got %d", e.ValueINRPaise)
	}
	if e.FeeINRPaise != 5_00 {
		t.Fatalf("expected fee preserved separately, got %d", e.FeeINRPaise)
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


package consumer

import (
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/calculator"
)

func TestPayloadToLedgerEntry_BuyFeeIncludedInCostBasis(t *testing.T) {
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
		t.Fatalf("expected buy value 10500 paise (cost basis), got %d", e.ValueINRPaise)
	}
	if e.FeeINRPaise != 5_00 {
		t.Fatalf("expected fee preserved separately, got %d", e.FeeINRPaise)
	}
}

func TestPayloadToLedgerEntry_AirdropCreatesBuyLot(t *testing.T) {
	value := int64(250_00)
	p := LedgerUpdatedPayload{
		ID:            "reward-1",
		UserID:        "u1",
		Type:          "AIRDROP",
		Asset:         "ETH",
		Amount:        "1.5",
		ValueINRPaise: &value,
		Timestamp:     mustTime(t, "2026-01-01T00:00:00Z"),
	}

	e, err := payloadToLedgerEntry(p)
	if err != nil {
		t.Fatalf("payloadToLedgerEntry: %v", err)
	}
	if got, want := e.Type, calculator.LedgerEntryBuy; got != want {
		t.Fatalf("entry type = %q, want %q", got, want)
	}
	if got, want := e.ValueINRPaise, int64(250_00); got != want {
		t.Fatalf("value paise = %d, want %d", got, want)
	}
}

func TestPayloadToLedgerEntry_DepositAndWithdrawalMapToNonTaxableInventoryDirections(t *testing.T) {
	deposit, err := payloadToLedgerEntry(LedgerUpdatedPayload{
		ID:            "dep-1",
		UserID:        "u1",
		Type:          "DEPOSIT",
		Asset:         "BTC",
		Amount:        "0.25",
		ValueINRPaise: int64Ptr(2500),
		Timestamp:     mustTime(t, "2026-01-01T00:00:00Z"),
	})
	if err != nil {
		t.Fatalf("deposit payloadToLedgerEntry: %v", err)
	}
	if got, want := deposit.Type, calculator.LedgerEntryBuy; got != want {
		t.Fatalf("deposit type = %q, want %q", got, want)
	}

	withdrawal, err := payloadToLedgerEntry(LedgerUpdatedPayload{
		ID:            "wd-1",
		UserID:        "u1",
		Type:          "WITHDRAWAL",
		Asset:         "BTC",
		Amount:        "0.10",
		ValueINRPaise: int64Ptr(1000),
		Timestamp:     mustTime(t, "2026-01-02T00:00:00Z"),
	})
	if err != nil {
		t.Fatalf("withdrawal payloadToLedgerEntry: %v", err)
	}
	if got, want := withdrawal.Type, calculator.LedgerEntrySell; got != want {
		t.Fatalf("withdrawal type = %q, want %q", got, want)
	}
}

func TestPayloadToLedgerEntry_SwapRequiresDirectionAndMapsByEntryType(t *testing.T) {
	_, err := payloadToLedgerEntry(LedgerUpdatedPayload{
		ID:            "swap-missing-direction",
		UserID:        "u1",
		Type:          "SWAP",
		Asset:         "ETH",
		Amount:        "1",
		ValueINRPaise: int64Ptr(10000),
		Timestamp:     mustTime(t, "2026-01-01T00:00:00Z"),
	})
	if err == nil {
		t.Fatal("expected swap without entry_type to fail")
	}

	inflow, err := payloadToLedgerEntry(LedgerUpdatedPayload{
		ID:            "swap-in",
		UserID:        "u1",
		Type:          "SWAP",
		EntryType:     "INFLOW",
		Asset:         "ETH",
		Amount:        "1",
		ValueINRPaise: int64Ptr(10000),
		Timestamp:     mustTime(t, "2026-01-01T00:00:00Z"),
	})
	if err != nil {
		t.Fatalf("swap inflow payloadToLedgerEntry: %v", err)
	}
	if got, want := inflow.Type, calculator.LedgerEntryBuy; got != want {
		t.Fatalf("swap inflow type = %q, want %q", got, want)
	}

	outflow, err := payloadToLedgerEntry(LedgerUpdatedPayload{
		ID:            "swap-out",
		UserID:        "u1",
		Type:          "SWAP",
		EntryType:     "OUTFLOW",
		Asset:         "BTC",
		Amount:        "0.1",
		ValueINRPaise: int64Ptr(12000),
		Timestamp:     mustTime(t, "2026-01-01T00:00:00Z"),
	})
	if err != nil {
		t.Fatalf("swap outflow payloadToLedgerEntry: %v", err)
	}
	if got, want := outflow.Type, calculator.LedgerEntrySell; got != want {
		t.Fatalf("swap outflow type = %q, want %q", got, want)
	}
}

func TestIncrementalFeePolicy_BuyFeesIncludedSellFeesNotDeducted(t *testing.T) {
	buyValue := int64(100_00)
	buyFee := int64(5_00)
	sellValue := int64(150_00)
	sellFee := int64(7_00)

	buy, err := payloadToLedgerEntry(LedgerUpdatedPayload{
		ID:            "buy-1",
		UserID:        "u1",
		Type:          "BUY",
		Asset:         "BTC",
		Amount:        "1",
		ValueINRPaise: &buyValue,
		FeeINRPaise:   &buyFee,
		Timestamp:     mustTime(t, "2026-01-01T00:00:00Z"),
	})
	if err != nil {
		t.Fatalf("buy payloadToLedgerEntry: %v", err)
	}

	sell, err := payloadToLedgerEntry(LedgerUpdatedPayload{
		ID:            "sell-1",
		UserID:        "u1",
		Type:          "SELL",
		Asset:         "BTC",
		Amount:        "1",
		ValueINRPaise: &sellValue,
		FeeINRPaise:   &sellFee,
		Timestamp:     mustTime(t, "2026-01-02T00:00:00Z"),
	})
	if err != nil {
		t.Fatalf("sell payloadToLedgerEntry: %v", err)
	}

	engine := calculator.NewFIFOEngine()
	if _, _, err := engine.ApplyEntry(buy); err != nil {
		t.Fatalf("apply buy: %v", err)
	}
	matches, unmatched, err := engine.ApplyEntry(sell)
	if err != nil {
		t.Fatalf("apply sell: %v", err)
	}
	if len(unmatched) != 0 {
		t.Fatalf("unexpected unmatched sells: %+v", unmatched)
	}
	if len(matches) != 1 {
		t.Fatalf("matches = %d, want 1", len(matches))
	}
	// profit = proceeds - (cost + buy_fee) - sell_fee (MVP policy; configurable).
	if got, want := matches[0].ProfitINRPaise, int64(38_00); got != want {
		t.Fatalf("profit = %d, want %d", got, want)
	}
	if got, want := matches[0].FeeINRPaise, sellFee; got != want {
		t.Fatalf("allocated fee = %d, want %d", got, want)
	}
}

func int64Ptr(v int64) *int64 {
	return &v
}

func mustTime(t *testing.T, s string) (ts time.Time) {
	t.Helper()
	tt, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatalf("time.Parse: %v", err)
	}
	return tt
}


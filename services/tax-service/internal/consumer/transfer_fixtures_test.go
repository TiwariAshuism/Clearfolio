package consumer

import (
	"math/big"
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/calculator"
)

func TestTransferFixtures_MoveLotsBetweenSources_PreservesCost(t *testing.T) {
	engineFrom := calculator.NewFIFOEngineWithConfig(calculator.FIFOConfig{DeductSellFee: true})
	engineTo := calculator.NewFIFOEngineWithConfig(calculator.FIFOConfig{DeductSellFee: true})

	from := "binance"
	to := "vault"
	ts := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)

	one := new(big.Rat).SetInt64(1)
	half := new(big.Rat).SetFrac64(1, 2)

	engineFrom.SetLots("BTC", from, []*calculator.BuyLot{
		{
			EntryID:          "buy-1",
			Source:           from,
			Timestamp:        ts.Add(-24 * time.Hour),
			QuantityRem:      one,
			CostRemINRPaise:  10_000,
		},
	})

	// Transfer represented as a 0-value SELL out of "from".
	matches, unmatched, err := engineFrom.ApplyEntry(calculator.LedgerEntry{
		ID:            "xfer-out",
		UserID:        "u1",
		Type:          calculator.LedgerEntrySell,
		Asset:         "BTC",
		Source:        from,
		Amount:        half,
		ValueINRPaise: 0,
		FeeINRPaise:   0,
		Timestamp:     ts,
	})
	if err != nil {
		t.Fatalf("apply transfer sell: %v", err)
	}
	if len(unmatched) != 0 {
		t.Fatalf("unexpected unmatched: %+v", unmatched)
	}
	if len(matches) != 1 {
		t.Fatalf("matches=%d want 1", len(matches))
	}

	// Add matched cost as lots to the "to" bucket.
	if _, _, err := engineTo.ApplyEntry(calculator.LedgerEntry{
		ID:            "xfer-in",
		UserID:        "u1",
		Type:          calculator.LedgerEntryBuy,
		Asset:         "BTC",
		Source:        to,
		Amount:        new(big.Rat).Set(matches[0].Quantity),
		ValueINRPaise: matches[0].CostINRPaise,
		FeeINRPaise:   0,
		Timestamp:     ts,
	}); err != nil {
		t.Fatalf("apply transfer buy: %v", err)
	}

	toLots := engineTo.Lots("BTC", to)
	if len(toLots) != 1 {
		t.Fatalf("to lots=%d want 1", len(toLots))
	}
	if got, want := toLots[0].CostRemINRPaise, matches[0].CostINRPaise; got != want {
		t.Fatalf("to cost=%d want %d", got, want)
	}
	if toLots[0].Source != to {
		t.Fatalf("to lot source=%q want %q", toLots[0].Source, to)
	}
}


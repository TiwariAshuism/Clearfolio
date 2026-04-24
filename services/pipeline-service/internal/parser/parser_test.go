package parser

import (
	"strings"
	"testing"
	"time"
)

func TestParseTradesCSV_PreservesDecimalStrings(t *testing.T) {
	csv := "symbol,side,price,qty,fee,fee_asset,fee_value_in_inr,timestamp\nBTCUSDT,BUY,30000.000,0.1000,0.0005,BTC,1000.00,2026-01-01T10:00:00Z\n"

	rows, err := ParseTradesCSV(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("ParseTradesCSV: %v", err)
	}
	if got, want := len(rows), 1; got != want {
		t.Fatalf("row count = %d, want %d", got, want)
	}
	if got, want := rows[0].Price, "30000.000"; got != want {
		t.Fatalf("price = %q, want %q", got, want)
	}
	if got, want := rows[0].Qty, "0.1000"; got != want {
		t.Fatalf("qty = %q, want %q", got, want)
	}
	if rows[0].FeeValueInINR == nil || *rows[0].FeeValueInINR != "1000.00" {
		t.Fatalf("fee_value_in_inr not preserved")
	}
}

func TestParseBinanceTrade_UsesDecimalStrings(t *testing.T) {
	now := time.Date(2026, time.January, 1, 10, 0, 0, 0, time.UTC)
	trade, err := ParseBinanceTrade(BinanceTrade{
		Symbol:           "BTCUSDT",
		Side:             "BUY",
		Price:            "30000.000",
		Qty:              "0.1000",
		Commission:       "0.0005",
		CommissionAsset:  "BTC",
	}, now)
	if err != nil {
		t.Fatalf("ParseBinanceTrade: %v", err)
	}
	if got, want := trade.Price, "30000.000"; got != want {
		t.Fatalf("price = %q, want %q", got, want)
	}
	if got, want := trade.Amount, "0.1000"; got != want {
		t.Fatalf("amount = %q, want %q", got, want)
	}
	if got, want := trade.Fee, "0.0005"; got != want {
		t.Fatalf("fee = %q, want %q", got, want)
	}
}

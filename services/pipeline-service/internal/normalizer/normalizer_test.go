package normalizer

import (
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/parser"
)

func TestMakeReferenceID_NormalizesEquivalentDecimals(t *testing.T) {
	ts := time.Date(2026, time.April, 24, 12, 0, 0, 0, time.UTC)

	a := MakeReferenceID("u1", "csv", ts, "BTC", "BUY", "1.2300", "10.500")
	b := MakeReferenceID("u1", "csv", ts, "BTC", "BUY", "1.23", "10.5")

	if a != b {
		t.Fatalf("expected equivalent decimals to hash the same, got %q vs %q", a, b)
	}
}

func TestFromParsedTrade_UsesStringDecimalsAndPaise(t *testing.T) {
	tx, err := FromParsedTrade("u1", "csv", parser.ParsedTrade{
		Type:         "BUY",
		Asset:        "BTC",
		QuoteAsset:   "USDT",
		Amount:       "0.1",
		Price:        "30000",
		Fee:          "0.0005",
		FeeAsset:     "BTC",
		FeeValueInINR: strPtr("1000"),
		Timestamp:    time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	}, Converter{USDINRRate: 80})
	if err != nil {
		t.Fatalf("FromParsedTrade: %v", err)
	}

	if got, want := tx.Amount, "0.1"; got != want {
		t.Fatalf("amount = %q, want %q", got, want)
	}
	if got, want := tx.Price, "30000"; got != want {
		t.Fatalf("price = %q, want %q", got, want)
	}
	if got, want := tx.ValueNative, "3000"; got != want {
		t.Fatalf("value native = %q, want %q", got, want)
	}
	if got, want := tx.ValueInINRPaise, int64(24_000_000); got != want {
		t.Fatalf("value paise = %d, want %d", got, want)
	}
	if got, want := tx.FeeValueInINRPaise, int64(100_000); got != want {
		t.Fatalf("fee paise = %d, want %d", got, want)
	}
}

func strPtr(v string) *string {
	return &v
}

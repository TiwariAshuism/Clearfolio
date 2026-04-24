package handler

import (
	"strings"
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
	gofrresponse "gofr.dev/pkg/gofr/http/response"
)

func TestBuildScheduleVDAFile(t *testing.T) {
	file, err := buildScheduleVDAFile([]repository.ScheduleVDARow{
		{
			Asset:            "BTC",
			SellEntryID:      "sell-1",
			BuyEntryID:       "buy-1",
			MatchedQtyText:   "0.1",
			ProceedsPaise:    100000,
			CostPaise:        80000,
			FeePaise:         1000,
			ProfitPaise:      20000,
			TaxPaise:         6000,
			TDSPaise:         1000,
			SellOccurredAt:   time.Date(2026, time.April, 24, 0, 0, 0, 0, time.UTC),
			BuyOccurredAt:    time.Date(2025, time.December, 12, 0, 0, 0, 0, time.UTC),
			SellSource:       "binance",
			BuySource:        "binance",
			SellCounterparty: "wallet-a",
			BuyCounterparty:  "wallet-b",
			SellGroupID:      "grp-sell",
			BuyGroupID:       "grp-buy",
		},
	})
	if err != nil {
		t.Fatalf("buildScheduleVDAFile: %v", err)
	}

	resp, ok := file.(gofrresponse.File)
	if !ok {
		t.Fatalf("expected gofr response file, got %T", file)
	}
	if got, want := resp.ContentType, "text/csv"; got != want {
		t.Fatalf("content type = %q, want %q", got, want)
	}
	content := string(resp.Content)
	if !strings.Contains(content, "date_of_acquisition,date_of_transfer,asset,qty") {
		t.Fatalf("missing csv header: %s", content)
	}
	if !strings.Contains(content, "BTC,0.1,100000,80000,1000,20000,6000,1000,sell-1,buy-1,binance,binance") {
		t.Fatalf("missing csv row: %s", content)
	}
}

package handler

import (
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/calculator"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
	gofrresponse "gofr.dev/pkg/gofr/http/response"
)

func TestBuildScheduleVDAFile(t *testing.T) {
	actual := int64(900)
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
			ActualTDSPaise:   &actual,
			SellOccurredAt:   time.Date(2026, time.April, 24, 0, 0, 0, 0, time.UTC),
			BuyOccurredAt:    time.Date(2025, time.December, 12, 0, 0, 0, 0, time.UTC),
			SellSource:       "binance",
			BuySource:        "binance",
			SellCounterparty: "wallet-a",
			BuyCounterparty:  "wallet-b",
			SellGroupID:      "grp-sell",
			BuyGroupID:       "grp-buy",
			SellOrderID:      "ord-sell",
			BuyOrderID:       "ord-buy",
			SellTradeID:      "trade-sell",
			BuyTradeID:       "trade-buy",
			SellTransactionType: "SELL",
			BuyTransactionType:  "BUY",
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
	if !strings.Contains(content, "actual_tds_inr_paise,tds_delta_inr_paise") {
		t.Fatalf("missing tds reconciliation header fields: %s", content)
	}
	if !strings.Contains(content, "sell_order_id,buy_order_id,sell_trade_id,buy_trade_id,sell_transaction_type,buy_transaction_type") {
		t.Fatalf("missing audit header fields: %s", content)
	}
	if !strings.Contains(content, "BTC,0.1,100000,80000,1000,20000,6000,1000,900,-100,sell-1,buy-1,binance,binance,wallet-a,wallet-b,grp-sell,grp-buy,ord-sell,ord-buy,trade-sell,trade-buy,SELL,BUY") {
		t.Fatalf("missing csv row: %s", content)
	}
}

func TestScheduleVDAItemIncludesAuditFields(t *testing.T) {
	actual := int64(1500)
	item := scheduleVDAItem(repository.ScheduleVDARow{
		Asset:               "BTC",
		SellEntryID:         "sell-1",
		BuyEntryID:          "buy-1",
		MatchedQtyText:      "0.5",
		ProceedsPaise:       150000,
		CostPaise:           120000,
		FeePaise:            500,
		ProfitPaise:         30000,
		TaxPaise:            9000,
		TDSPaise:            1500,
		ActualTDSPaise:      &actual,
		SellOccurredAt:      time.Date(2026, time.April, 24, 0, 0, 0, 0, time.UTC),
		BuyOccurredAt:       time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC),
		SellSource:          "binance",
		BuySource:           "wazirx",
		SellCounterparty:    "wallet-a",
		BuyCounterparty:     "wallet-b",
		SellGroupID:         "g1",
		BuyGroupID:          "g2",
		SellOrderID:         "o1",
		BuyOrderID:          "o2",
		SellTradeID:         "t1",
		BuyTradeID:          "t2",
		SellTransactionType: "SPEND",
		BuyTransactionType:  "BUY",
	})

	if got, want := item["sell_order_id"], "o1"; got != want {
		t.Fatalf("sell_order_id = %v, want %v", got, want)
	}
	if got, want := item["sell_transaction_type"], "SPEND"; got != want {
		t.Fatalf("sell_transaction_type = %v, want %v", got, want)
	}
	if got, want := item["actual_tds_inr_paise"], int64(1500); got != want {
		t.Fatalf("actual_tds_inr_paise = %v, want %v", got, want)
	}
	if got, want := item["tds_delta_inr_paise"], int64(0); got != want {
		t.Fatalf("tds_delta_inr_paise = %v, want %v", got, want)
	}
	if got, want := item["fee_inr_paise"], int64(500); got != want {
		t.Fatalf("fee_inr_paise = %v, want %v", got, want)
	}
}

func TestLedgerTradeToEntry_RecomputeFeePolicy_BuyFeesIncludedSellFeesNotDeducted(t *testing.T) {
	buy, err := ledgerTradeToEntry("u1", repository.LedgerTrade{
		EntryID:      "buy-1",
		Asset:        "BTC",
		Kind:         "BUY",
		Source:       "binance",
		QtyText:      "1",
		ValueINRText: "100.00",
		FeeINRText:   "5.00",
		OccurredAt:   time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("ledgerTradeToEntry buy: %v", err)
	}
	sell, err := ledgerTradeToEntry("u1", repository.LedgerTrade{
		EntryID:      "sell-1",
		Asset:        "BTC",
		Kind:         "SELL",
		Source:       "binance",
		QtyText:      "1",
		ValueINRText: "150.00",
		FeeINRText:   "7.00",
		OccurredAt:   time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("ledgerTradeToEntry sell: %v", err)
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
	// profit = proceeds - (cost + buy_fee). sell_fee is tracked but not deducted.
	if got, want := matches[0].ProfitINRPaise, int64(45_00); got != want {
		t.Fatalf("profit = %d, want %d", got, want)
	}
	if got, want := matches[0].FeeINRPaise, int64(7_00); got != want {
		t.Fatalf("fee = %d, want %d", got, want)
	}

	if matches[0].Quantity.Cmp(new(big.Rat).SetInt64(1)) != 0 {
		t.Fatalf("quantity = %s, want 1", matches[0].Quantity.RatString())
	}
}

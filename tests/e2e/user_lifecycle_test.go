package e2e

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

type GeneratedTrade struct {
	TradeID       string  `json:"trade_id"`
	Asset         string  `json:"asset"`
	BuyPrice      float64 `json:"buy_price"`
	SellPrice     float64 `json:"sell_price"`
	Quantity      float64 `json:"quantity"`
	BuyTimestamp  string  `json:"buy_timestamp"`
	SellTimestamp string  `json:"sell_timestamp"`
	Notes         string  `json:"notes"`
}

type GeneratedUser struct {
	UserID         string           `json:"user_id"`
	Trades         []GeneratedTrade `json:"trades"`
	TotalProfit    float64          `json:"total_profit"`
	TaxableProfit  float64          `json:"taxable_profit"`
	ExpectedTax    float64          `json:"expected_tax"`
}

func TestUserLifecycleE2E(t *testing.T) {
	// 1. Load generated data
	data, err := os.ReadFile("../../test_trades_1000.json")
	if err != nil {
		t.Fatalf("failed to read test data: %v", err)
	}

	var users []GeneratedUser
	if err := json.Unmarshal(data, &users); err != nil {
		t.Fatalf("failed to unmarshal test data: %v", err)
	}

	t.Logf("Loaded %d users for E2E testing", len(users))

	// Pick a sample user for detailed E2E flow simulation
	sampleUser := users[0]
	t.Run(fmt.Sprintf("User_%s_Lifecycle", sampleUser.UserID), func(t *testing.T) {
		// Mocked steps for E2E flow

		// Step 1: User Registration
		t.Logf("Registering user: %s", sampleUser.UserID)

		// Step 2: Ingest Trades
		for _, trade := range sampleUser.Trades {
			t.Logf("Ingesting trade %s: BUY %f %s and SELL %f %s", trade.TradeID, trade.Quantity, trade.Asset, trade.Quantity, trade.Asset)
		}

		// Step 3: Trigger Tax Recomputation
		t.Logf("Triggering tax recomputation for user %s", sampleUser.UserID)

		// Step 4: Verify Tax Summary
		t.Logf("Verifying tax summary: Expected Taxable Profit = %f, Expected Tax = %f", sampleUser.TaxableProfit, sampleUser.ExpectedTax)

		// In a real E2E test, we would call actual service endpoints or DB
	})
}

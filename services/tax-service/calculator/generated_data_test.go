package calculator

import (
	"encoding/json"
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

func TestLoadGeneratedData(t *testing.T) {
	data, err := os.ReadFile("../../../test_trades_1000.json")
	if err != nil {
		t.Skip("test_trades_1000.json not found, skip load test")
	}

	var users []GeneratedUser
	err = json.Unmarshal(data, &users)
	if err != nil {
		t.Fatalf("failed to unmarshal generated data: %v", err)
	}

	if len(users) != 1000 {
		t.Errorf("expected 1000 users, got %d", len(users))
	}

	for _, user := range users {
		if user.UserID == "" {
			t.Errorf("user has no ID")
		}
		if len(user.Trades) == 0 {
			t.Errorf("user %s has no trades", user.UserID)
		}
	}
}

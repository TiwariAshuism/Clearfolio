package calculator

import (
	"encoding/json"
	"os"
	"testing"
)

func TestLoadGeneratedData(t *testing.T) {
	// From services/portfolio-service/internal/calculator, the root is 4 levels up
	data, err := os.ReadFile("../../../../test_trades_1000.json")
	if err != nil {
		t.Skip("test_trades_1000.json not found, skip load test")
	}

	var users []interface{}
	err = json.Unmarshal(data, &users)
	if err != nil {
		t.Fatalf("failed to unmarshal generated data: %v", err)
	}

	if len(users) != 1000 {
		t.Errorf("expected 1000 users, got %d", len(users))
	}
}

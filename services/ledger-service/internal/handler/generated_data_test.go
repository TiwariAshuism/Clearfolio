package handler

import (
	"encoding/json"
	"os"
	"testing"
)

func TestGeneratedDataValidation(t *testing.T) {
	// From services/ledger-service/internal/handler, testdata is at ../../testdata
	data, err := os.ReadFile("../../testdata/test_trades_1000.json")
	if err != nil {
		t.Fatal(err)
	}

	var users []map[string]interface{}
	if err := json.Unmarshal(data, &users); err != nil {
		t.Fatal(err)
	}

	if len(users) != 1000 {
		t.Errorf("expected 1000 users, got %d", len(users))
	}
}

package repository

import (
	"os"
	"strings"
	"testing"
)

func TestDatabasePopulation(t *testing.T) {
	sqlData, err := os.ReadFile("../../../seed_data.sql")
	if err != nil {
		t.Skip("seed_data.sql not found, skip population test")
	}

	sql := string(sqlData)
	if !strings.Contains(sql, "INSERT INTO ledger_entries") {
		t.Errorf("seed_data.sql missing ledger_entries insertion")
	}
}

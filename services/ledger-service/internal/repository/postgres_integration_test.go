//go:build integration

package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/shared/db"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestIngestTransaction_DedupAndFeeValueInINR(t *testing.T) {
	t.Parallel()

	dsn := os.Getenv("LEDGER_SERVICE_INTEGRATION_DB_URL")
	if dsn == "" {
		t.Skip("LEDGER_SERVICE_INTEGRATION_DB_URL not set")
	}

	pool, err := db.NewPostgresPool(context.Background(), dsn)
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	repo := repository.NewPostgresLedgerRepository(pool)

	now := time.Now().UTC()

	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	err = repo.IngestTransaction(context.Background(), tx, repository.IngestTransactionInput{
		ID:            "txn_test_1",
		UserID:        "u1",
		Type:          "BUY",
		Asset:         "BTC",
		Amount:        0.1,
		Price:         30000,
		ValueInINR:     3000000,
		Fee:           0.0005,
		FeeAsset:      "BTC",
		FeeValueInINR: 1000,
		Timestamp:     now,
	})
	if err != nil {
		_ = tx.Rollback(context.Background())
		t.Fatalf("ingest: %v", err)
	}
	if err := tx.Commit(context.Background()); err != nil {
		t.Fatalf("commit: %v", err)
	}

	// Re-ingest should be idempotent.
	tx2, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("begin tx2: %v", err)
	}
	err = repo.IngestTransaction(context.Background(), tx2, repository.IngestTransactionInput{
		ID:            "txn_test_1",
		UserID:        "u1",
		Type:          "BUY",
		Asset:         "BTC",
		Amount:        0.1,
		Price:         30000,
		ValueInINR:     3000000,
		Fee:           0.0005,
		FeeAsset:      "BTC",
		FeeValueInINR: 1000,
		Timestamp:     now,
	})
	if err != nil {
		_ = tx2.Rollback(context.Background())
		t.Fatalf("ingest dedup: %v", err)
	}
	if err := tx2.Commit(context.Background()); err != nil {
		t.Fatalf("commit2: %v", err)
	}

	// Verify cashflow picks up fee_value_in_inr (1000).
	row, err := repo.CashflowByUserID(context.Background(), "u1")
	if err != nil {
		t.Fatalf("cashflow: %v", err)
	}

	var fee float64
	if err := row.FeeInInr.Scan(&fee); err != nil {
		t.Fatalf("scan fee: %v", err)
	}
	if fee < 1000 {
		t.Fatalf("expected fee >= 1000, got %v", fee)
	}
}

func TestIngestTransaction_DepositWithdrawalTransfer(t *testing.T) {
	t.Parallel()

	dsn := os.Getenv("LEDGER_SERVICE_INTEGRATION_DB_URL")
	if dsn == "" {
		t.Skip("LEDGER_SERVICE_INTEGRATION_DB_URL not set")
	}

	pool, err := db.NewPostgresPool(context.Background(), dsn)
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	repo := repository.NewPostgresLedgerRepository(pool)
	now := time.Now().UTC()

	tests := []repository.IngestTransactionInput{
		{
			ID:        "txn_dep_1",
			UserID:    "u1",
			Type:      "DEPOSIT",
			Asset:     "USDT",
			Amount:    100,
			Price:     1,
			ValueInINR: 8300,
			Fee:       0,
			FeeAsset:  "INR",
			Timestamp: now,
		},
		{
			ID:        "txn_wd_1",
			UserID:    "u1",
			Type:      "WITHDRAWAL",
			Asset:     "USDT",
			Amount:    50,
			Price:     1,
			ValueInINR: 4150,
			Fee:       0,
			FeeAsset:  "INR",
			Timestamp: now,
		},
		{
			ID:        "txn_xfer_1",
			UserID:    "u1",
			Type:      "TRANSFER",
			Asset:     "BTC",
			Amount:    0.01,
			Price:     30000,
			ValueInINR: 300000,
			Fee:       0,
			FeeAsset:  "INR",
			Timestamp: now,
		},
	}

	for _, in := range tests {
		tx, err := repo.BeginTx(context.Background())
		if err != nil {
			t.Fatalf("begin tx: %v", err)
		}
		if err := repo.IngestTransaction(context.Background(), tx, in); err != nil {
			_ = tx.Rollback(context.Background())
			t.Fatalf("ingest %s: %v", in.Type, err)
		}
		if err := tx.Commit(context.Background()); err != nil {
			t.Fatalf("commit: %v", err)
		}
	}

	// Sanity: timeline returns entries for the user.
	entries, err := repo.TimelineByUserID(context.Background(), "u1")
	if err != nil {
		t.Fatalf("timeline: %v", err)
	}
	if len(entries) == 0 {
		t.Fatalf("expected timeline entries")
	}

	// Ensure at least one entry has a valid occurred_at.
	if !entries[0].OccurredAt.Valid {
		t.Fatalf("expected occurred_at valid")
	}
	_ = pgtype.Numeric{} // keep pgtype imported if needed by future asserts
}


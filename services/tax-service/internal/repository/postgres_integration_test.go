//go:build integration

package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/shared/db"
)

func TestOutboxEnqueueAndFetch(t *testing.T) {
	t.Parallel()

	dsn := os.Getenv("TAX_SERVICE_INTEGRATION_DB_URL")
	if dsn == "" {
		t.Skip("TAX_SERVICE_INTEGRATION_DB_URL not set")
	}

	pool, err := db.NewPostgresPool(context.Background(), dsn)
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	repo := repository.NewPostgresTaxRepository(pool)

	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()

	key := "k1"
	if err := repo.OutboxEnqueue(context.Background(), tx, "tax.calculated.v1", &key, []byte(`{"a":1}`)); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if err := tx.Commit(context.Background()); err != nil {
		t.Fatalf("commit: %v", err)
	}

	rows, err := repo.OutboxFetchUnpublished(context.Background(), 10)
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if len(rows) == 0 {
		t.Fatalf("expected outbox rows")
	}
}

func TestInsightRateLimit(t *testing.T) {
	t.Parallel()

	dsn := os.Getenv("TAX_SERVICE_INTEGRATION_DB_URL")
	if dsn == "" {
		t.Skip("TAX_SERVICE_INTEGRATION_DB_URL not set")
	}

	pool, err := db.NewPostgresPool(context.Background(), dsn)
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	repo := repository.NewPostgresTaxRepository(pool)

	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()

	allowed, err := repo.InsightTryRateLimit(context.Background(), tx, "u1", "SELL_TAX_TRIGGERED", 10*time.Minute, 2)
	if err != nil || !allowed {
		t.Fatalf("expected first allowed, err=%v allowed=%v", err, allowed)
	}

	allowed, err = repo.InsightTryRateLimit(context.Background(), tx, "u1", "SELL_TAX_TRIGGERED", 10*time.Minute, 2)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if allowed {
		t.Fatalf("expected second to be rate-limited")
	}
}


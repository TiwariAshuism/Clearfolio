//go:build integration

package consumer_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/consumer"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/service"
	"github.com/ashutoshkumar/crypto-app/shared/db"
	"github.com/jackc/pgx/v5"
)

func TestInboxIdempotency(t *testing.T) {
	t.Parallel()

	dsn := os.Getenv("NOTIFICATION_SERVICE_INTEGRATION_DB_URL")
	if dsn == "" {
		t.Skip("NOTIFICATION_SERVICE_INTEGRATION_DB_URL not set")
	}

	pool, err := db.NewPostgresPool(context.Background(), dsn)
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	repo := repository.NewPostgresRepository(pool)
	svc := service.NewService(repo, nil, nil, nil, nil, nil)

	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()

	payload := []byte(`{"id":"i1","user_id":"u1","type":"tax_spike","severity":"high","dedup_key":"u1:tax_spike:2026-01-01"}`)
	key := "k1"
	ok1, err := repo.InboxTryInsert(context.Background(), tx, consumer.TopicInsightGenerated, 0, 1, &key, payload)
	if err != nil || !ok1 {
		t.Fatalf("first insert: err=%v ok=%v", err, ok1)
	}
	ok2, err := repo.InboxTryInsert(context.Background(), tx, consumer.TopicInsightGenerated, 0, 1, &key, payload)
	if err != nil {
		t.Fatalf("second insert err=%v", err)
	}
	if ok2 {
		t.Fatalf("expected second insert to be deduped")
	}
}

var _ = time.Second
var _ = pgx.ErrNoRows
var _ = model.Notification{}


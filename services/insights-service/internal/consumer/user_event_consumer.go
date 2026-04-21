package consumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/service"
	"github.com/segmentio/kafka-go"
)

type ConsumerConfig struct {
	Brokers []string
	GroupID string
}

// LedgerUpdatedPayload is a minimal contract: we only need user_id.
type LedgerUpdatedPayload struct {
	UserID string `json:"user_id"`
}

// TaxCalculatedPayload is a minimal contract: we only need user_id.
type TaxCalculatedPayload struct {
	UserID string `json:"user_id"`
}

type UserEventConsumer struct {
	log  *slog.Logger
	repo *repository.Repository
	svc  *service.Service
	pub  events.Publisher

	ledgerReader *kafka.Reader
	taxReader    *kafka.Reader
}

func NewUserEventConsumer(
	cfg ConsumerConfig,
	repo *repository.Repository,
	svc *service.Service,
	pub events.Publisher,
	log *slog.Logger,
) *UserEventConsumer {
	if log == nil {
		log = slog.Default()
	}
	group := cfg.GroupID
	if group == "" {
		group = "insights-service"
	}

	return &UserEventConsumer{
		log:  log,
		repo: repo,
		svc:  svc,
		pub:  pub,
		ledgerReader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:        cfg.Brokers,
			GroupID:        group,
			Topic:          TopicLedgerUpdated,
			MinBytes:       1,
			MaxBytes:       10e6,
			CommitInterval: time.Second,
		}),
		taxReader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:        cfg.Brokers,
			GroupID:        group,
			Topic:          TopicTaxCalculated,
			MinBytes:       1,
			MaxBytes:       10e6,
			CommitInterval: time.Second,
		}),
	}
}

func (c *UserEventConsumer) Close() error {
	if c == nil {
		return nil
	}
	if c.ledgerReader != nil {
		_ = c.ledgerReader.Close()
	}
	if c.taxReader != nil {
		_ = c.taxReader.Close()
	}
	return nil
}

func (c *UserEventConsumer) Run(ctx context.Context) {
	go c.consumeLoop(ctx, c.ledgerReader, TopicLedgerUpdated)
	go c.consumeLoop(ctx, c.taxReader, TopicTaxCalculated)
}

func (c *UserEventConsumer) consumeLoop(ctx context.Context, r *kafka.Reader, topic string) {
	backoff := time.Second
	for {
		msg, err := r.FetchMessage(ctx)
		if err != nil {
			return
		}

		if err := c.processMessage(ctx, msg, topic); err != nil {
			c.log.Warn("insights ingestion failed", "err", err, "topic", topic)
			time.Sleep(backoff)
			if backoff < 30*time.Second {
				backoff *= 2
			}
			continue
		}

		_ = r.CommitMessages(ctx, msg)
		backoff = time.Second
	}
}

func (c *UserEventConsumer) processMessage(ctx context.Context, msg kafka.Message, topic string) error {
	tx, err := c.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	key := string(msg.Key)
	var mk *string
	if key != "" {
		mk = &key
	}

	inserted, err := c.repo.InboxTryInsert(ctx, tx, topic, int(msg.Partition), msg.Offset, mk, msg.Value)
	if err != nil {
		return err
	}
	if !inserted {
		return tx.Commit(ctx)
	}

	userID := ""
	switch topic {
	case TopicLedgerUpdated:
		var p LedgerUpdatedPayload
		if err := json.Unmarshal(msg.Value, &p); err == nil {
			userID = p.UserID
		}
	case TopicTaxCalculated:
		var p TaxCalculatedPayload
		if err := json.Unmarshal(msg.Value, &p); err == nil {
			userID = p.UserID
		}
	}

	if userID == "" {
		_ = c.repo.InboxMarkFailed(ctx, tx, topic, int(msg.Partition), msg.Offset, "missing user_id")
		_ = c.repo.InboxMarkProcessed(ctx, tx, topic, int(msg.Partition), msg.Offset)
		return tx.Commit(ctx)
	}

	if err := c.svc.OnUserChanged(ctx, userID); err != nil {
		_ = c.repo.InboxMarkFailed(ctx, tx, topic, int(msg.Partition), msg.Offset, err.Error())
		_ = c.repo.InboxMarkProcessed(ctx, tx, topic, int(msg.Partition), msg.Offset)
		return tx.Commit(ctx)
	}

	// Best-effort: publish "insight.generated" events is handled via outbox in
	// future; for MVP we publish directly per generated insight is omitted to
	// keep flow deterministic.
	_ = c.pub

	if err := c.repo.InboxMarkProcessed(ctx, tx, topic, int(msg.Partition), msg.Offset); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

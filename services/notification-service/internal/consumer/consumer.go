package consumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/service"
	"github.com/segmentio/kafka-go"
)

const TopicInsightGenerated = "insight.generated"

type ConsumerConfig struct {
	Brokers []string
	GroupID string
}

type InsightConsumer struct {
	log    *slog.Logger
	repo   *repository.Repository
	svc    *service.Service
	reader *kafka.Reader
}

func NewInsightConsumer(
	cfg ConsumerConfig,
	repo *repository.Repository,
	svc *service.Service,
	log *slog.Logger,
) *InsightConsumer {
	if log == nil {
		log = slog.Default()
	}
	group := cfg.GroupID
	if group == "" {
		group = "notification-service"
	}

	return &InsightConsumer{
		log:  log,
		repo: repo,
		svc:  svc,
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:        cfg.Brokers,
			GroupID:        group,
			Topic:          TopicInsightGenerated,
			MinBytes:       1,
			MaxBytes:       10e6,
			CommitInterval: time.Second,
		}),
	}
}

func (c *InsightConsumer) Close() error {
	if c == nil {
		return nil
	}
	if c.reader != nil {
		return c.reader.Close()
	}
	return nil
}

func (c *InsightConsumer) Run(ctx context.Context) {
	backoff := time.Second
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			c.log.Error("failed to fetch message", "err", err)
			time.Sleep(backoff)
			continue
		}

		if err := c.processMessage(ctx, msg); err != nil {
			c.log.Warn("notification processing failed", "err", err, "topic", TopicInsightGenerated)
			time.Sleep(backoff)
			if backoff < 30*time.Second {
				backoff *= 2
			}
			continue
		}

		_ = c.reader.CommitMessages(ctx, msg)
		backoff = time.Second
	}
}

func (c *InsightConsumer) processMessage(ctx context.Context, msg kafka.Message) error {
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

	inserted, err := c.repo.InboxTryInsert(ctx, tx, TopicInsightGenerated, int(msg.Partition), msg.Offset, mk, msg.Value)
	if err != nil {
		return err
	}
	if !inserted {
		return tx.Commit(ctx)
	}

	var insight model.Insight
	if err := json.Unmarshal(msg.Value, &insight); err != nil {
		_ = c.repo.InboxMarkFailed(ctx, tx, TopicInsightGenerated, int(msg.Partition), msg.Offset, "invalid_json: "+err.Error())
		return tx.Commit(ctx)
	}

	if insight.UserID == "" {
		_ = c.repo.InboxMarkFailed(ctx, tx, TopicInsightGenerated, int(msg.Partition), msg.Offset, "missing_user_id")
		return tx.Commit(ctx)
	}

	if err := c.svc.ProcessInsight(ctx, tx, &insight); err != nil {
		_ = c.repo.InboxMarkFailed(ctx, tx, TopicInsightGenerated, int(msg.Partition), msg.Offset, err.Error())
		return tx.Commit(ctx)
	}

	if err := c.repo.InboxMarkProcessed(ctx, tx, TopicInsightGenerated, int(msg.Partition), msg.Offset); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

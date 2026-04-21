package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/repository"
	"github.com/segmentio/kafka-go"
)

const TopicTransactionProcessed = "transaction.processed.v1"

// TransactionProcessedPayload is the JSON contract published by pipeline-service.
// Keep this in sync with pipeline-service's normalized transaction schema.
type TransactionProcessedPayload struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	Type          string    `json:"type"`
	OrderID       string    `json:"order_id,omitempty"`
	TradeID       string    `json:"trade_id,omitempty"`
	Asset         string    `json:"asset"`
	Amount        float64   `json:"amount"`
	Price         float64   `json:"price"`
	QuoteAsset    string    `json:"quote_asset"`
	ValueNative   float64   `json:"value_native"`
	ValueInINR    float64   `json:"value_in_inr"`
	Fee           float64   `json:"fee"`
	FeeAsset      string    `json:"fee_asset"`
	FeeValueInINR float64   `json:"fee_value_in_inr"`
	Timestamp     time.Time `json:"timestamp"`
	Source        string    `json:"source"`
}

// ParseBrokers splits a comma-separated broker list from environment variables.
func ParseBrokers(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

type PipelineConsumer struct {
	log  *slog.Logger
	repo *repository.LedgerRepository
	pub  *events.KafkaWriterPublisher
	r    *kafka.Reader
}

func NewPipelineConsumer(brokers []string, groupID string, repo *repository.LedgerRepository, pub *events.KafkaWriterPublisher, log *slog.Logger) *PipelineConsumer {
	if log == nil {
		log = slog.Default()
	}
	if groupID == "" {
		groupID = "ledger-service"
	}

	rd := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		GroupID:        groupID,
		Topic:          TopicTransactionProcessed,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
	})

	return &PipelineConsumer{log: log, repo: repo, pub: pub, r: rd}
}

func (c *PipelineConsumer) Close() error {
	if c == nil || c.r == nil {
		return nil
	}
	return c.r.Close()
}

func (c *PipelineConsumer) Run(ctx context.Context) {
	backoff := time.Second
	for {
		msg, err := c.r.FetchMessage(ctx)
		if err != nil {
			return
		}

		var tx TransactionProcessedPayload
		if err := json.Unmarshal(msg.Value, &tx); err != nil {
			c.log.Warn("invalid transaction payload", "err", err)
			_ = c.repo.AddDeadLetter(ctx, TopicTransactionProcessed, string(msg.Key), msg.Value, err.Error())
			_ = c.r.CommitMessages(ctx, msg)
			continue
		}

		if err := c.ingest(ctx, tx); err != nil {
			c.log.Warn("ledger ingest failed", "err", err, "id", tx.ID)
			// Backoff + dead-letter permanent errors.
			if errors.Is(err, repository.ErrInvalidTransaction) {
				_ = c.repo.AddDeadLetter(ctx, TopicTransactionProcessed, tx.ID, msg.Value, err.Error())
				_ = c.r.CommitMessages(ctx, msg)
				continue
			}

			time.Sleep(backoff)
			if backoff < 30*time.Second {
				backoff *= 2
			}
			continue
		}

		_ = c.r.CommitMessages(ctx, msg)
		backoff = time.Second
	}
}

func (c *PipelineConsumer) ingest(ctx context.Context, tx TransactionProcessedPayload) error {
	dbtx, err := c.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = dbtx.Rollback(ctx) }()

	err = c.repo.IngestTransaction(ctx, dbtx, repository.IngestTransactionInput{
		ID:         tx.ID,
		UserID:     tx.UserID,
		Type:       tx.Type,
		Asset:      tx.Asset,
		Amount:     tx.Amount,
		Price:      tx.Price,
		ValueInINR: tx.ValueInINR,
		Fee:        tx.Fee,
		FeeAsset:   tx.FeeAsset,
		FeeValueInINR: tx.FeeValueInINR,
		Timestamp:  tx.Timestamp,
		Source:     tx.Source,
	})
	if err != nil {
		return err
	}

	if err := dbtx.Commit(ctx); err != nil {
		return err
	}

	// Emit ledger.updated.v1 for downstream consumers (tax, portfolio, insights).
	// We publish after commit; duplicates are acceptable and should be handled by
	// consumers via idempotency.
	_ = events.PublishLedgerUpdated(ctx, c.pub, events.LedgerUpdatedPayload{
		ID:           tx.ID,
		UserID:       tx.UserID,
		Type:         tx.Type,
		Asset:        tx.Asset,
		Amount:       formatFloat(tx.Amount),
		ValueINR:     formatFloat(tx.ValueInINR),
		FeeValueINR:  formatFloat(tx.FeeValueInINR),
		Timestamp:    tx.Timestamp.UTC(),
		Source:       tx.Source,
	})

	return nil
}

func formatFloat(v float64) string {
	// Keep JSON stable and parseable; tax-service uses big.Rat.SetString.
	// Using -1 preserves precision without trailing zeros.
	return strconv.FormatFloat(v, 'f', -1, 64)
}


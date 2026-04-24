package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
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
	GroupID       string    `json:"group_id,omitempty"`
	Asset         string    `json:"asset"`
	Amount        string    `json:"amount"`
	Price         string    `json:"price,omitempty"`
	QuoteAsset    string    `json:"quote_asset"`
	ValueNative   string    `json:"value_native,omitempty"`
	ValueInINRPaise int64   `json:"value_in_inr_paise"`
	Fee           string    `json:"fee,omitempty"`
	FeeAsset      string    `json:"fee_asset"`
	FeeValueInINRPaise int64 `json:"fee_value_in_inr_paise,omitempty"`
	Timestamp     time.Time `json:"timestamp"`
	Source        string    `json:"source"`

	Description  string `json:"description,omitempty"`
	Category     string `json:"category,omitempty"`
	Counterparty string `json:"counterparty,omitempty"`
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
			if ctx.Err() != nil {
				return
			}
			c.log.Warn("kafka fetch failed", "err", err)
			time.Sleep(backoff)
			if backoff < 30*time.Second {
				backoff *= 2
			}
			continue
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

	// Thread audit fields into ledger_entries.metadata so downstream exports
	// (e.g., Schedule VDA) can include order/trade references when available.
	//
	// Backward compatibility: metadata remains optional; if we have no additional
	// audit fields beyond transaction_type, we omit it and allow the repository
	// to default to {"transaction_type": "<TYPE>"}.
	//
	// For virtual types normalized into BUY/SELL legs (e.g. SWAP, SPEND), we
	// persist transaction_type from Category so recompute can recover the
	// original semantics.
	var metadataJSON []byte
	txTypeForMetadata := tx.Type
	switch strings.ToUpper(strings.TrimSpace(tx.Category)) {
	case "SWAP", "SPEND":
		txTypeForMetadata = strings.ToUpper(strings.TrimSpace(tx.Category))
	}
	if strings.TrimSpace(tx.OrderID) != "" || strings.TrimSpace(tx.TradeID) != "" || txTypeForMetadata != tx.Type {
		meta := map[string]any{
			"transaction_type": txTypeForMetadata,
		}
		if oid := strings.TrimSpace(tx.OrderID); oid != "" {
			meta["order_id"] = oid
		}
		if tid := strings.TrimSpace(tx.TradeID); tid != "" {
			meta["trade_id"] = tid
		}
		b, err := json.Marshal(meta)
		if err != nil {
			return err
		}
		metadataJSON = b
	}

	err = c.repo.IngestTransaction(ctx, dbtx, repository.IngestTransactionInput{
		ID:         tx.ID,
		UserID:     tx.UserID,
		Type:       tx.Type,
		GroupID:    tx.GroupID,
		Asset:      tx.Asset,
		AmountText: tx.Amount,
		PriceText:  tx.Price,
		ValueINRPaise: tx.ValueInINRPaise,
		FeeText:    tx.Fee,
		FeeAsset:   tx.FeeAsset,
		FeeValueINRPaise: tx.FeeValueInINRPaise,
		Timestamp:  tx.Timestamp,
		Source:     tx.Source,
		Description: tx.Description,
		Category:    tx.Category,
		Counterparty: tx.Counterparty,
		MetadataJSON: metadataJSON,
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
	entryType := ""
	switch tx.Type {
	case "BUY":
		entryType = "INFLOW"
	case "SELL":
		entryType = "OUTFLOW"
	}
	_ = events.PublishLedgerUpdated(ctx, c.pub, events.LedgerUpdatedPayload{
		ID:           tx.ID,
		UserID:       tx.UserID,
		Type:         tx.Type,
		EntryType:    entryType,
		TransactionType: txTypeForMetadata,
		Asset:        tx.Asset,
		Amount:       tx.Amount,
		ValueINRPaise: tx.ValueInINRPaise,
		FeeINRPaise:  tx.FeeValueInINRPaise,
		FeeValueINRPaise: tx.FeeValueInINRPaise,
		Timestamp:    tx.Timestamp.UTC(),
		GroupID:      tx.GroupID,
		Source:       tx.Source,
		Counterparty: tx.Counterparty,
	})

	return nil
}


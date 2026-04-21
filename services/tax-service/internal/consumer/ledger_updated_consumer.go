package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/calculator"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/insights"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/rules"
	"github.com/segmentio/kafka-go"
)

const (
	TopicLedgerUpdated = "ledger.updated.v1"
	TopicTaxCalculated = "tax.calculated.v1"
)

type LedgerUpdatedConsumerConfig struct {
	Brokers []string
	GroupID string
}

// LedgerUpdatedPayload is the contract tax-service expects from ledger-service.
//
// It supports both styles:
// - type: "BUY"|"SELL"|"FEE" (already normalized)
// - entry_type: "INFLOW"|"OUTFLOW"|"FEE" coming from truth-ledger
//
// Monetary values are accepted as either:
// - value_in_inr (string decimal)
// - value_in_inr_paise (int64)
type LedgerUpdatedPayload struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Type      string    `json:"type,omitempty"`
	EntryType string    `json:"entry_type,omitempty"`
	Asset     string    `json:"asset"`
	Amount    string    `json:"amount"` // decimal string

	ValueINRPaise *int64 `json:"value_in_inr_paise,omitempty"`
	ValueINR      string `json:"value_in_inr,omitempty"` // decimal string

	FeeINRPaise *int64 `json:"fee_in_inr_paise,omitempty"`
	FeeINR      string `json:"fee_value_in_inr,omitempty"`

	Timestamp time.Time `json:"timestamp"`
}

type LedgerUpdatedConsumer struct {
	log     *slog.Logger
	repo    *repository.TaxRepository
	rules   *rules.IndiaVDA
	insights *insights.Engine
	pub     Publisher
	r       *kafka.Reader
}

func NewLedgerUpdatedConsumer(
	cfg LedgerUpdatedConsumerConfig,
	repo *repository.TaxRepository,
	ruleEngine *rules.IndiaVDA,
	insightEngine *insights.Engine,
	pub Publisher,
	log *slog.Logger,
) *LedgerUpdatedConsumer {
	if log == nil {
		log = slog.Default()
	}
	group := cfg.GroupID
	if group == "" {
		group = "tax-service"
	}
	rd := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupID:        group,
		Topic:          TopicLedgerUpdated,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
	})
	return &LedgerUpdatedConsumer{
		log:      log,
		repo:     repo,
		rules:    ruleEngine,
		insights: insightEngine,
		pub:      pub,
		r:        rd,
	}
}

func (c *LedgerUpdatedConsumer) Close() error {
	if c == nil || c.r == nil {
		return nil
	}
	return c.r.Close()
}

func (c *LedgerUpdatedConsumer) Run(ctx context.Context) {
	backoff := time.Second
	for {
		msg, err := c.r.FetchMessage(ctx)
		if err != nil {
			return
		}

		var p LedgerUpdatedPayload
		if err := json.Unmarshal(msg.Value, &p); err != nil {
			c.log.Warn("invalid ledger.updated payload", "err", err)
			_ = c.r.CommitMessages(ctx, msg)
			continue
		}

		if err := c.processMessage(ctx, msg, p); err != nil {
			c.log.Warn("tax ingestion failed", "err", err, "id", p.ID, "user_id", p.UserID)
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

func (c *LedgerUpdatedConsumer) processMessage(
	ctx context.Context,
	msg kafka.Message,
	p LedgerUpdatedPayload,
) error {
	dbtx, err := c.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = dbtx.Rollback(ctx) }()

	if err := c.repo.WithUserLock(ctx, dbtx, p.UserID); err != nil {
		return err
	}

	key := string(msg.Key)
	var mk *string
	if key != "" {
		mk = &key
	}

	inserted, err := c.repo.InboxTryInsert(
		ctx, dbtx, TopicLedgerUpdated, int(msg.Partition), msg.Offset, mk, msg.Value,
	)
	if err != nil {
		return err
	}
	if !inserted {
		// Duplicate message (same topic/partition/offset).
		return dbtx.Commit(ctx)
	}

	entry, err := payloadToLedgerEntry(p)
	if err != nil {
		_ = c.repo.InboxMarkFailed(ctx, dbtx, TopicLedgerUpdated, int(msg.Partition), msg.Offset, err.Error())
		return dbtx.Commit(ctx)
	}

	// Ignore standalone FEE entries in incremental mode. Fees should be provided
	// attached to BUY/SELL or handled via periodic recompute.
	if entry.Type == calculator.LedgerEntryFee {
		_ = c.repo.InboxMarkProcessed(ctx, dbtx, TopicLedgerUpdated, int(msg.Partition), msg.Offset)
		return dbtx.Commit(ctx)
	}

	if err := applyIncremental(ctx, dbtx, c.repo, c.rules, c.insights, c.pub, entry); err != nil {
		_ = c.repo.InboxMarkFailed(ctx, dbtx, TopicLedgerUpdated, int(msg.Partition), msg.Offset, err.Error())
		return dbtx.Commit(ctx)
	}

	if err := c.repo.InboxMarkProcessed(ctx, dbtx, TopicLedgerUpdated, int(msg.Partition), msg.Offset); err != nil {
		return err
	}

	return dbtx.Commit(ctx)
}

func payloadToLedgerEntry(p LedgerUpdatedPayload) (calculator.LedgerEntry, error) {
	if p.ID == "" || p.UserID == "" || p.Asset == "" {
		return calculator.LedgerEntry{}, errors.New("missing id/user_id/asset")
	}
	if p.Timestamp.IsZero() {
		return calculator.LedgerEntry{}, errors.New("missing timestamp")
	}

	qty := new(big.Rat)
	if _, ok := qty.SetString(p.Amount); !ok || qty.Sign() <= 0 {
		return calculator.LedgerEntry{}, fmt.Errorf("invalid amount %q", p.Amount)
	}

	kind := p.Type
	if kind == "" {
		switch p.EntryType {
		case "INFLOW":
			kind = "BUY"
		case "OUTFLOW":
			kind = "SELL"
		case "FEE":
			kind = "FEE"
		}
	}

	var valuePaise int64
	if p.ValueINRPaise != nil {
		valuePaise = *p.ValueINRPaise
	} else if p.ValueINR != "" {
		v, err := repository.INRStringToPaise(p.ValueINR)
		if err != nil {
			return calculator.LedgerEntry{}, err
		}
		valuePaise = v
	}

	var feePaise int64
	if p.FeeINRPaise != nil {
		feePaise = *p.FeeINRPaise
	} else if p.FeeINR != "" {
		v, err := repository.INRStringToPaise(p.FeeINR)
		if err != nil {
			return calculator.LedgerEntry{}, err
		}
		feePaise = v
	}

	var typ calculator.LedgerEntryType
	switch kind {
	case "BUY":
		typ = calculator.LedgerEntryBuy
		// Fee on BUY increases cost basis.
		valuePaise += feePaise
		feePaise = 0
	case "SELL":
		typ = calculator.LedgerEntrySell
	case "FEE":
		typ = calculator.LedgerEntryFee
	default:
		return calculator.LedgerEntry{}, fmt.Errorf("unknown kind %q", kind)
	}

	return calculator.LedgerEntry{
		ID:            p.ID,
		UserID:        p.UserID,
		Type:          typ,
		Asset:         p.Asset,
		Amount:        qty,
		ValueINRPaise: valuePaise,
		FeeINRPaise:   feePaise,
		Timestamp:     p.Timestamp.UTC(),
	}, nil
}


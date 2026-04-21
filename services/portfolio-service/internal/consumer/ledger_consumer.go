package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math/big"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/service"
	"github.com/segmentio/kafka-go"
)

type LedgerUpdatedPayload struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	EntryType string `json:"entry_type,omitempty"` // INFLOW|OUTFLOW|FEE
	Type      string `json:"type,omitempty"`       // BUY|SELL|FEE
	Asset     string `json:"asset"`
	Amount    string `json:"amount"`
	ValueINR  string `json:"value_in_inr,omitempty"`

	ValueINRPaise *int64 `json:"value_in_inr_paise,omitempty"`
	FeeINRPaise   *int64 `json:"fee_in_inr_paise,omitempty"`
	FeeINR        string `json:"fee_value_in_inr,omitempty"`

	Timestamp time.Time `json:"timestamp"`
}

type ConsumerConfig struct {
	Brokers []string
	GroupID string
}

type Consumer struct {
	log  *slog.Logger
	repo *repository.Repository
	svc  *service.Service
	r    *kafka.Reader
}

func NewLedgerConsumer(cfg ConsumerConfig, repo *repository.Repository, svc *service.Service, log *slog.Logger) *Consumer {
	if log == nil {
		log = slog.Default()
	}
	group := cfg.GroupID
	if group == "" {
		group = "portfolio-service"
	}
	rd := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupID:        group,
		Topic:          TopicLedgerUpdated,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
	})
	return &Consumer{log: log, repo: repo, svc: svc, r: rd}
}

func (c *Consumer) Close() error {
	if c == nil || c.r == nil {
		return nil
	}
	return c.r.Close()
}

func (c *Consumer) Run(ctx context.Context) {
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

		if err := c.process(ctx, msg, p); err != nil {
			c.log.Warn("portfolio ingestion failed", "err", err, "user_id", p.UserID)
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

func (c *Consumer) process(ctx context.Context, msg kafka.Message, p LedgerUpdatedPayload) error {
	if p.UserID == "" || p.Asset == "" {
		return errors.New("missing user_id/asset")
	}
	if p.Timestamp.IsZero() {
		return errors.New("missing timestamp")
	}
	qty := new(big.Rat)
	if _, ok := qty.SetString(p.Amount); !ok || qty.Sign() <= 0 {
		return errors.New("invalid amount")
	}

	tx, err := c.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := c.repo.WithUserLock(ctx, tx, p.UserID); err != nil {
		return err
	}

	key := string(msg.Key)
	var mk *string
	if key != "" {
		mk = &key
	}
	inserted, err := c.repo.InboxTryInsert(ctx, tx, TopicLedgerUpdated, int(msg.Partition), msg.Offset, mk, msg.Value)
	if err != nil {
		return err
	}
	if !inserted {
		return tx.Commit(ctx)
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
			return err
		}
		valuePaise = v
	}

	var feePaise int64
	if p.FeeINRPaise != nil {
		feePaise = *p.FeeINRPaise
	} else if p.FeeINR != "" {
		v, err := repository.INRStringToPaise(p.FeeINR)
		if err != nil {
			return err
		}
		feePaise = v
	}

	switch kind {
	case "BUY":
		// treat BUY fee as part of cost basis
		valuePaise += feePaise
		feePaise = 0
		if err := c.svc.ApplyBuy(ctx, tx, p.UserID, p.Asset, qty, valuePaise); err != nil {
			_ = c.repo.InboxMarkFailed(ctx, tx, TopicLedgerUpdated, int(msg.Partition), msg.Offset, err.Error())
			_ = c.repo.InboxMarkProcessed(ctx, tx, TopicLedgerUpdated, int(msg.Partition), msg.Offset)
			return tx.Commit(ctx)
		}
	case "SELL":
		if err := c.svc.ApplySell(ctx, tx, p.UserID, p.Asset, qty); err != nil {
			_ = c.repo.InboxMarkFailed(ctx, tx, TopicLedgerUpdated, int(msg.Partition), msg.Offset, err.Error())
			_ = c.repo.InboxMarkProcessed(ctx, tx, TopicLedgerUpdated, int(msg.Partition), msg.Offset)
			return tx.Commit(ctx)
		}
	case "FEE":
		// Standalone fees are ignored for holdings (they impact P&L later).
	default:
		_ = c.repo.InboxMarkFailed(ctx, tx, TopicLedgerUpdated, int(msg.Partition), msg.Offset, "unknown kind")
		_ = c.repo.InboxMarkProcessed(ctx, tx, TopicLedgerUpdated, int(msg.Partition), msg.Offset)
		return tx.Commit(ctx)
	}

	_ = c.repo.InboxMarkProcessed(ctx, tx, TopicLedgerUpdated, int(msg.Partition), msg.Offset)
	return tx.Commit(ctx)
}

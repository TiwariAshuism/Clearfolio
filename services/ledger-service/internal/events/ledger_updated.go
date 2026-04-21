package events

import (
	"context"
	"encoding/json"
	"time"
)

const TopicLedgerUpdated = "ledger.updated.v1"

// LedgerUpdatedPayload is emitted after ledger ingestion commits.
// It is designed to be consumed by tax-service.
type LedgerUpdatedPayload struct {
	ID        string    `json:"id"`        // reference_id (pipeline txn id)
	UserID    string    `json:"user_id"`
	Type      string    `json:"type"`      // BUY|SELL|DEPOSIT|WITHDRAWAL|TRANSFER
	Asset     string    `json:"asset"`
	Amount    string    `json:"amount"`    // decimal string
	ValueINRPaise int64 `json:"value_in_inr_paise"`
	FeeValueINRPaise int64 `json:"fee_value_in_inr_paise,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	GroupID   string    `json:"group_id,omitempty"`
	Source    string    `json:"source,omitempty"`
	Counterparty string `json:"counterparty,omitempty"`
}

func PublishLedgerUpdated(
	ctx context.Context,
	pub *KafkaWriterPublisher,
	p LedgerUpdatedPayload,
) error {
	if pub == nil {
		return nil
	}
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return pub.Publish(ctx, TopicLedgerUpdated, p.UserID+":"+p.ID, b)
}


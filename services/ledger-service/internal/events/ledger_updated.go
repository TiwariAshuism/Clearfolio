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
	Type      string    `json:"type"`      // BUY|SELL|DEPOSIT|WITHDRAWAL|TRANSFER (stable for downstream)
	EntryType string    `json:"entry_type,omitempty"` // INFLOW|OUTFLOW|FEE (optional; used for SWAP leg direction)
	TransactionType string `json:"transaction_type,omitempty"` // SWAP|SPEND|BUY|SELL... (audit classification)
	Asset     string    `json:"asset"`
	Amount    string    `json:"amount"`    // decimal string
	ValueINRPaise int64 `json:"value_in_inr_paise"`
	// FeeINRPaise is the fee value in INR paise for this reference_id (if any).
	// Kept under the tax/portfolio consumer-friendly json tag.
	FeeINRPaise int64 `json:"fee_in_inr_paise,omitempty"`
	// FeeValueINRPaise is a deprecated alias kept for backward compatibility
	// with older payload expectations.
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


package model

import "time"

// NormalizedTransaction is the single internal format produced by pipeline-service.
// It is designed to be consumed by downstream services (ledger, tax, insights).
type NormalizedTransaction struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	Type       string    `json:"type"` // BUY | SELL | DEPOSIT | WITHDRAWAL | TRANSFER | SPEND | AIRDROP | STAKE_REWARD | MINING_REWARD | SWAP
	OrderID    string    `json:"order_id,omitempty"`
	TradeID    string    `json:"trade_id,omitempty"`
	GroupID    string    `json:"group_id,omitempty"`
	Asset      string    `json:"asset"`
	Amount     string    `json:"amount"` // decimal string
	Price      string    `json:"price,omitempty"` // decimal string (required for BUY/SELL legs)
	QuoteAsset string    `json:"quote_asset"`
	ValueNative string   `json:"value_native,omitempty"` // decimal string
	ValueInINRPaise int64 `json:"value_in_inr_paise"` // INR paise
	Fee        string    `json:"fee,omitempty"` // decimal string
	FeeAsset   string    `json:"fee_asset"`
	FeeValueInINRPaise int64 `json:"fee_value_in_inr_paise,omitempty"` // INR paise
	Timestamp  time.Time `json:"timestamp"`
	Source     string    `json:"source"`

	// Optional metadata for downstream services and reporting.
	Description  string `json:"description,omitempty"`
	Category     string `json:"category,omitempty"`
	Counterparty string `json:"counterparty,omitempty"`

	// SWAP support (MVP): if Type == "SWAP", pipeline will split into two linked
	// legs using these fields.
	ToAsset      string `json:"to_asset,omitempty"`
	ToAmount     string `json:"to_amount,omitempty"` // decimal string
	ToValueInINRPaise int64 `json:"to_value_in_inr_paise,omitempty"`
}


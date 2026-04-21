package model

import "time"

// NormalizedTransaction is the single internal format produced by pipeline-service.
// It is designed to be consumed by downstream services (ledger, tax, insights).
type NormalizedTransaction struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	Type       string    `json:"type"` // BUY | SELL | DEPOSIT | WITHDRAWAL | TRANSFER
	OrderID    string    `json:"order_id,omitempty"`
	TradeID    string    `json:"trade_id,omitempty"`
	Asset      string    `json:"asset"`
	Amount     float64   `json:"amount"`
	Price      float64   `json:"price"`
	QuoteAsset string    `json:"quote_asset"`
	ValueNative float64  `json:"value_native"`
	ValueInINR float64   `json:"value_in_inr"`
	Fee        float64   `json:"fee"`
	FeeAsset   string    `json:"fee_asset"`
	FeeValueInINR float64 `json:"fee_value_in_inr"`
	Timestamp  time.Time `json:"timestamp"`
	Source     string    `json:"source"`
}


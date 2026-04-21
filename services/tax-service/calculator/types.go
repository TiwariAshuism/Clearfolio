package calculator

import (
	"errors"
	"fmt"
	"math/big"
	"time"
)

// LedgerEntryType is the normalized type emitted by ledger-service.
type LedgerEntryType string

const (
	LedgerEntryBuy LedgerEntryType = "BUY"
	LedgerEntrySell LedgerEntryType = "SELL"
	LedgerEntryFee LedgerEntryType = "FEE"
)

// LedgerEntry is the canonical input into the tax calculator.
//
// Money is represented as INR paise (int64) to avoid floating-point drift.
// Quantity is represented as a rational number for exactness.
//
// Notes:
// - For MVP FIFO matching, BUY and SELL entries are used.
// - Fees may be provided on the SELL entry (FeeINRPaise).
// - Standalone FEE entries are supported for transport, but allocation is a
//   higher-level concern; they are currently ignored by the FIFO matcher unless
//   attached to SELL via FeeINRPaise.
type LedgerEntry struct {
	ID          string
	UserID      string
	Type        LedgerEntryType
	Asset       string
	Source      string
	Amount      *big.Rat
	ValueINRPaise int64
	FeeINRPaise int64
	Timestamp   time.Time
}

// Validate checks basic invariants of the entry.
func (e LedgerEntry) Validate() error {
	if e.ID == "" {
		return errors.New("id is required")
	}
	if e.UserID == "" {
		return errors.New("user_id is required")
	}
	if e.Asset == "" {
		return errors.New("asset is required")
	}
	// Source is optional; empty means "default" bucket.
	if e.Amount == nil {
		return errors.New("amount is required")
	}
	if e.Amount.Sign() <= 0 {
		return fmt.Errorf("amount must be > 0; got %s", e.Amount.RatString())
	}
	switch e.Type {
	case LedgerEntryBuy, LedgerEntrySell, LedgerEntryFee:
	default:
		return fmt.Errorf("unknown type %q", e.Type)
	}
	if e.ValueINRPaise < 0 {
		return errors.New("value_in_inr_paise must be >= 0")
	}
	if e.FeeINRPaise < 0 {
		return errors.New("fee_in_inr_paise must be >= 0")
	}
	if e.Timestamp.IsZero() {
		return errors.New("timestamp is required")
	}
	return nil
}

// ParseQuantity parses a base-10 quantity string (e.g., "0.1") into a rational.
func ParseQuantity(s string) (*big.Rat, error) {
	if s == "" {
		return nil, errors.New("quantity string is empty")
	}
	r := new(big.Rat)
	if _, ok := r.SetString(s); !ok {
		return nil, fmt.Errorf("invalid quantity %q", s)
	}
	if r.Sign() <= 0 {
		return nil, fmt.Errorf("quantity must be > 0; got %q", s)
	}
	return r, nil
}


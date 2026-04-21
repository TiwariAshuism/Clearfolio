package parser

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// BinanceTrade is a minimal shape for exchange trade payloads.
// Example input:
// {
//   "symbol": "BTCUSDT",
//   "side": "BUY",
//   "price": "30000",
//   "qty": "0.1",
//   "commission": "10"
// }
type BinanceTrade struct {
	Symbol     string `json:"symbol"`
	Side       string `json:"side"`
	Price      string `json:"price"`
	Qty        string `json:"qty"`
	Commission string `json:"commission"`
	// CommissionAsset is optional on some exchange APIs.
	CommissionAsset string `json:"commissionAsset,omitempty"`
	// OrderID and TradeID are critical for partial fills (one order, many fills).
	OrderID string `json:"order_id,omitempty"`
	TradeID string `json:"trade_id,omitempty"`
	Time       int64  `json:"time,omitempty"` // unix ms (optional)
}

type ParsedTrade struct {
	Type      string
	Asset     string
	QuoteAsset string
	Amount    float64
	Price     float64
	Fee       float64
	FeeAsset  string
	FeeValueInINR *float64
	Timestamp time.Time
	OrderID   string
	TradeID   string
}

var ErrInvalidTrade = errors.New("invalid trade")

func ParseBinanceTrade(t BinanceTrade, now time.Time) (ParsedTrade, error) {
	symbol := strings.TrimSpace(t.Symbol)
	side := strings.ToUpper(strings.TrimSpace(t.Side))
	if symbol == "" || (side != "BUY" && side != "SELL") {
		return ParsedTrade{}, ErrInvalidTrade
	}

	price, err := strconv.ParseFloat(strings.TrimSpace(t.Price), 64)
	if err != nil || price <= 0 {
		return ParsedTrade{}, ErrInvalidTrade
	}
	qty, err := strconv.ParseFloat(strings.TrimSpace(t.Qty), 64)
	if err != nil || qty <= 0 {
		return ParsedTrade{}, ErrInvalidTrade
	}
	fee, err := strconv.ParseFloat(strings.TrimSpace(t.Commission), 64)
	if err != nil || fee < 0 {
		return ParsedTrade{}, ErrInvalidTrade
	}

	asset := symbol
	// Minimal heuristic: BTCUSDT -> BTC, ETHINR -> ETH.
	// You can upgrade this later with exchange metadata.
	quoteAsset := ""
	for _, quote := range []string{"USDT", "INR", "USD"} {
		if strings.HasSuffix(symbol, quote) {
			asset = strings.TrimSuffix(symbol, quote)
			quoteAsset = quote
			break
		}
	}
	asset = strings.TrimSpace(asset)
	if asset == "" {
		return ParsedTrade{}, ErrInvalidTrade
	}

	ts := now
	if t.Time > 0 {
		ts = time.UnixMilli(t.Time).UTC()
	}

	feeAsset := strings.TrimSpace(t.CommissionAsset)
	if feeAsset == "" {
		feeAsset = "INR"
	}

	return ParsedTrade{
		Type:      side,
		Asset:     asset,
		QuoteAsset: quoteAsset,
		Amount:    qty,
		Price:     price,
		Fee:       fee,
		FeeAsset:  feeAsset,
		Timestamp: ts,
		OrderID:   strings.TrimSpace(t.OrderID),
		TradeID:   strings.TrimSpace(t.TradeID),
	}, nil
}


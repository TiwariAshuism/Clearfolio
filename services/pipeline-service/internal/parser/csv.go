package parser

import (
	"encoding/csv"
	"errors"
	"io"
	"strings"
	"time"
)

// CSVTradeRow is the normalized row extracted from a CSV file.
// Expected headers (case-insensitive):
// symbol, side, price, qty, fee, timestamp
type CSVTradeRow struct {
	Symbol    string
	Side      string
	Price     string
	Qty       string
	Fee       string
	FeeAsset  string
	FeeValueInINR *string
	OrderID   string
	TradeID   string
	Timestamp time.Time
}

var ErrInvalidCSV = errors.New("invalid csv")

func ParseTradesCSV(r io.Reader) ([]CSVTradeRow, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err != nil {
		return nil, ErrInvalidCSV
	}

	idx := map[string]int{}
	for i, h := range header {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}

	required := []string{"symbol", "side", "price", "qty", "fee", "timestamp"}
	for _, k := range required {
		if _, ok := idx[k]; !ok {
			return nil, ErrInvalidCSV
		}
	}

	var out []CSVTradeRow
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, ErrInvalidCSV
		}

		get := func(key string) string {
			return strings.TrimSpace(rec[idx[key]])
		}

		price := get("price")
		if !isPositiveDecimal(price) {
			return nil, ErrInvalidCSV
		}
		qty := get("qty")
		if !isPositiveDecimal(qty) {
			return nil, ErrInvalidCSV
		}
		fee := get("fee")
		if !isNonNegativeDecimal(fee) {
			return nil, ErrInvalidCSV
		}

		ts, err := time.Parse(time.RFC3339, get("timestamp"))
		if err != nil {
			return nil, ErrInvalidCSV
		}

		var feeAsset string
		if i, ok := idx["fee_asset"]; ok {
			feeAsset = strings.ToUpper(strings.TrimSpace(rec[i]))
		}
		var feeValueInINR *string
		if i, ok := idx["fee_value_in_inr"]; ok {
			raw := strings.TrimSpace(rec[i])
			if raw != "" {
				if !isPositiveDecimal(raw) {
					return nil, ErrInvalidCSV
				}
				feeValueInINR = &raw
			}
		}

		var orderID, tradeID string
		if i, ok := idx["order_id"]; ok {
			orderID = strings.TrimSpace(rec[i])
		}
		if i, ok := idx["trade_id"]; ok {
			tradeID = strings.TrimSpace(rec[i])
		}

		out = append(out, CSVTradeRow{
			Symbol:    get("symbol"),
			Side:      strings.ToUpper(get("side")),
			Price:     price,
			Qty:       qty,
			Fee:       fee,
			FeeAsset:  feeAsset,
			FeeValueInINR: feeValueInINR,
			OrderID:   orderID,
			TradeID:   tradeID,
			Timestamp: ts.UTC(),
		})
	}

	return out, nil
}

func isPositiveDecimal(s string) bool {
	return parseDecimalSign(s) > 0
}

func isNonNegativeDecimal(s string) bool {
	return parseDecimalSign(s) >= 0
}

func parseDecimalSign(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return -1
	}
	dotSeen := false
	nonZeroDigit := false
	for i, r := range s {
		if r == '-' {
			if i != 0 {
				return -1
			}
			return -1
		}
		if r == '.' {
			if dotSeen {
				return -1
			}
			dotSeen = true
			continue
		}
		if r < '0' || r > '9' {
			return -1
		}
		if r != '0' {
			nonZeroDigit = true
		}
	}
	if nonZeroDigit {
		return 1
	}
	return 0
}


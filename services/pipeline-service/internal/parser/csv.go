package parser

import (
	"encoding/csv"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"
)

// CSVTradeRow is the normalized row extracted from a CSV file.
// Expected headers (case-insensitive):
// symbol, side, price, qty, fee, timestamp
type CSVTradeRow struct {
	Symbol    string
	Side      string
	Price     float64
	Qty       float64
	Fee       float64
	FeeAsset  string
	FeeValueInINR *float64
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

		price, err := strconv.ParseFloat(get("price"), 64)
		if err != nil || price <= 0 {
			return nil, ErrInvalidCSV
		}
		qty, err := strconv.ParseFloat(get("qty"), 64)
		if err != nil || qty <= 0 {
			return nil, ErrInvalidCSV
		}
		fee, err := strconv.ParseFloat(get("fee"), 64)
		if err != nil || fee < 0 {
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
		var feeValueInINR *float64
		if i, ok := idx["fee_value_in_inr"]; ok {
			raw := strings.TrimSpace(rec[i])
			if raw != "" {
				v, err := strconv.ParseFloat(raw, 64)
				if err != nil || v <= 0 {
					return nil, ErrInvalidCSV
				}
				feeValueInINR = &v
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


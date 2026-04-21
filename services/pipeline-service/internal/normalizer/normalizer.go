package normalizer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/parser"
)

type Converter struct {
	USDINRRate float64
	AssetINR   map[string]float64
}

func (c Converter) ToINR(value float64, quoteAsset string) (float64, bool) {
	qa := strings.ToUpper(strings.TrimSpace(quoteAsset))
	switch qa {
	case "", "INR":
		return value, true
	case "USD", "USDT":
		if c.USDINRRate <= 0 {
			return 0, false
		}
		return value * c.USDINRRate, true
	default:
		if c.AssetINR != nil {
			if rate, ok := c.AssetINR[qa]; ok && rate > 0 {
				return value * rate, true
			}
		}
		return 0, false
	}
}

func MakeReferenceID(userID string, source string, ts time.Time, asset string, typ string, amount float64, price float64) string {
	raw := fmt.Sprintf("%s|%s|%s|%s|%s|%.12f|%.12f",
		strings.TrimSpace(userID),
		strings.TrimSpace(source),
		ts.UTC().Format(time.RFC3339Nano),
		strings.ToUpper(strings.TrimSpace(asset)),
		strings.ToUpper(strings.TrimSpace(typ)),
		amount,
		price,
	)
	sum := sha256.Sum256([]byte(raw))
	return "txn_" + hex.EncodeToString(sum[:16])
}

func FromParsedTrade(userID string, source string, p parser.ParsedTrade, conv Converter) (model.NormalizedTransaction, error) {
	valueNative := p.Amount * p.Price
	// Prefer exchange-provided trade id for partial fills (strongest idempotency key).
	// Fallback: deterministic hash.
	id := ""
	if strings.TrimSpace(p.TradeID) != "" {
		id = "txn_" + strings.ToLower(strings.TrimSpace(source)) + "_trade_" + strings.TrimSpace(p.TradeID)
	} else {
		id = MakeReferenceID(userID, source, p.Timestamp, p.Asset, p.Type, p.Amount, p.Price)
	}

	valueInINR, ok := conv.ToINR(valueNative, p.QuoteAsset)
	if !ok {
		// If quote asset is unknown, fail fast: don't emit bad events.
		return model.NormalizedTransaction{}, fmt.Errorf("unsupported quote asset: %s", p.QuoteAsset)
	}

	feeValueInINR, ok := conv.ToINR(p.Fee, p.FeeAsset)
	if !ok {
		// Fee can be in crypto; allow upstream override.
		if p.FeeValueInINR == nil || *p.FeeValueInINR <= 0 {
			return model.NormalizedTransaction{}, fmt.Errorf("unsupported fee asset: %s", p.FeeAsset)
		}
		feeValueInINR = *p.FeeValueInINR
	}

	return model.NormalizedTransaction{
		ID:         id,
		UserID:     userID,
		Type:       p.Type,
		OrderID:    strings.TrimSpace(p.OrderID),
		TradeID:    strings.TrimSpace(p.TradeID),
		Asset:      strings.ToUpper(p.Asset),
		Amount:     p.Amount,
		Price:      p.Price,
		QuoteAsset: strings.ToUpper(strings.TrimSpace(p.QuoteAsset)),
		ValueNative: valueNative,
		ValueInINR: valueInINR,
		Fee:        p.Fee,
		FeeAsset:   strings.ToUpper(p.FeeAsset),
		FeeValueInINR: feeValueInINR,
		Timestamp:  p.Timestamp.UTC(),
		Source:     source,
	}, nil
}


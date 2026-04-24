package normalizer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strconv"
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

func MakeReferenceID(userID string, source string, ts time.Time, asset string, typ string, amount string, price string) string {
	raw := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s",
		strings.TrimSpace(userID),
		strings.TrimSpace(source),
		ts.UTC().Format(time.RFC3339Nano),
		strings.ToUpper(strings.TrimSpace(asset)),
		strings.ToUpper(strings.TrimSpace(typ)),
		normalizeDecimalString(amount),
		normalizeDecimalString(price),
	)
	sum := sha256.Sum256([]byte(raw))
	return "txn_" + hex.EncodeToString(sum[:16])
}

func FromParsedTrade(userID string, source string, p parser.ParsedTrade, conv Converter) (model.NormalizedTransaction, error) {
	amountRat, err := parseDecimalRat(p.Amount)
	if err != nil || amountRat.Sign() <= 0 {
		return model.NormalizedTransaction{}, fmt.Errorf("invalid amount %q", p.Amount)
	}
	priceRat, err := parseDecimalRat(p.Price)
	if err != nil || priceRat.Sign() <= 0 {
		return model.NormalizedTransaction{}, fmt.Errorf("invalid price %q", p.Price)
	}
	feeRat, err := parseDecimalRat(p.Fee)
	if err != nil || feeRat.Sign() < 0 {
		return model.NormalizedTransaction{}, fmt.Errorf("invalid fee %q", p.Fee)
	}
	valueNativeRat := new(big.Rat).Mul(amountRat, priceRat)
	valueNative := ratToDecimalString(valueNativeRat, 18)
	// Prefer exchange-provided trade id for partial fills (strongest idempotency key).
	// Fallback: deterministic hash.
	id := ""
	if strings.TrimSpace(p.TradeID) != "" {
		id = "txn_" + strings.ToLower(strings.TrimSpace(source)) + "_trade_" + strings.TrimSpace(p.TradeID)
	} else {
		id = MakeReferenceID(userID, source, p.Timestamp, p.Asset, p.Type, p.Amount, p.Price)
	}

	valueINRPaise, ok, err := conv.ToINRPaise(valueNativeRat, p.QuoteAsset)
	if !ok {
		// If quote asset is unknown, fail fast: don't emit bad events.
		return model.NormalizedTransaction{}, fmt.Errorf("unsupported quote asset: %s", p.QuoteAsset)
	}
	if err != nil {
		return model.NormalizedTransaction{}, err
	}

	var feeValueINRPaise int64
	if feeRat.Sign() > 0 {
		feeValueINRPaise, ok, err = conv.ToINRPaise(feeRat, p.FeeAsset)
		if !ok {
			// Fee can be in crypto; allow upstream override.
			if p.FeeValueInINR == nil || strings.TrimSpace(*p.FeeValueInINR) == "" {
				return model.NormalizedTransaction{}, fmt.Errorf("unsupported fee asset: %s", p.FeeAsset)
			}
			feeValueINRPaise, err = decimalINRToPaise(*p.FeeValueInINR)
			if err != nil || feeValueINRPaise <= 0 {
				return model.NormalizedTransaction{}, fmt.Errorf("invalid fee_value_in_inr %q", *p.FeeValueInINR)
			}
		} else if err != nil {
			return model.NormalizedTransaction{}, err
		}
	}

	return model.NormalizedTransaction{
		ID:         id,
		UserID:     userID,
		Type:       p.Type,
		OrderID:    strings.TrimSpace(p.OrderID),
		TradeID:    strings.TrimSpace(p.TradeID),
		Asset:      strings.ToUpper(p.Asset),
		Amount:     normalizeDecimalString(p.Amount),
		Price:      normalizeDecimalString(p.Price),
		QuoteAsset: strings.ToUpper(strings.TrimSpace(p.QuoteAsset)),
		ValueNative: valueNative,
		ValueInINRPaise: valueINRPaise,
		Fee:        normalizeDecimalString(p.Fee),
		FeeAsset:   strings.ToUpper(p.FeeAsset),
		FeeValueInINRPaise: feeValueINRPaise,
		Timestamp:  p.Timestamp.UTC(),
		Source:     source,
	}, nil
}

func (c Converter) ToINRPaise(value *big.Rat, quoteAsset string) (int64, bool, error) {
	if value == nil {
		return 0, false, fmt.Errorf("value is nil")
	}
	qa := strings.ToUpper(strings.TrimSpace(quoteAsset))
	switch qa {
	case "", "INR":
		paise, err := ratToPaise(value)
		return paise, true, err
	case "USD", "USDT":
		if c.USDINRRate <= 0 {
			return 0, false, nil
		}
		rateRat, err := parseDecimalRat(strconv.FormatFloat(c.USDINRRate, 'f', -1, 64))
		if err != nil {
			return 0, false, err
		}
		paise, err := ratToPaise(new(big.Rat).Mul(value, rateRat))
		return paise, true, err
	default:
		if c.AssetINR != nil {
			if rate, ok := c.AssetINR[qa]; ok && rate > 0 {
				rateRat, err := parseDecimalRat(strconv.FormatFloat(rate, 'f', -1, 64))
				if err != nil {
					return 0, false, err
				}
				paise, err := ratToPaise(new(big.Rat).Mul(value, rateRat))
				return paise, true, err
			}
		}
		return 0, false, nil
	}
}

func parseDecimalRat(s string) (*big.Rat, error) {
	r := new(big.Rat)
	if _, ok := r.SetString(strings.TrimSpace(s)); !ok {
		return nil, fmt.Errorf("invalid decimal %q", s)
	}
	return r, nil
}

func ratToPaise(r *big.Rat) (int64, error) {
	if r == nil {
		return 0, fmt.Errorf("nil rat")
	}
	scaled := new(big.Rat).Mul(r, big.NewRat(100, 1))
	n := new(big.Int).Set(scaled.Num())
	d := new(big.Int).Set(scaled.Denom())
	q, rem := new(big.Int).QuoRem(n, d, new(big.Int))
	rem.Mul(rem, big.NewInt(2))
	if rem.Cmp(d) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if !q.IsInt64() {
		return 0, fmt.Errorf("paise overflow")
	}
	return q.Int64(), nil
}

func decimalINRToPaise(v string) (int64, error) {
	r, err := parseDecimalRat(v)
	if err != nil {
		return 0, err
	}
	return ratToPaise(r)
}

func normalizeDecimalString(s string) string {
	r, err := parseDecimalRat(s)
	if err != nil {
		return strings.TrimSpace(s)
	}
	return ratToDecimalString(r, 18)
}

func ratToDecimalString(r *big.Rat, scale int) string {
	if r == nil {
		return "0"
	}
	out := r.FloatString(scale)
	if strings.Contains(out, ".") {
		out = strings.TrimRight(out, "0")
		out = strings.TrimRight(out, ".")
	}
	if out == "" {
		return "0"
	}
	return out
}


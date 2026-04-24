package handler

import (
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/model"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

type ManualHandler struct {
	ingest *IngestHandler
}

func NewManualHandler(ingest *IngestHandler) *ManualHandler {
	return &ManualHandler{ingest: ingest}
}

// IngestNormalized is the strict system contract ingestion endpoint.
// It is useful for:
// - other parsers
// - replay / backfill
// - future exchange connectors
func (h *ManualHandler) IngestNormalized(ctx *gofr.Context) (interface{}, error) {
	var tx model.NormalizedTransaction
	if err := ctx.Bind(&tx); err != nil {
		return nil, err
	}

	uid, ok := middleware.UserIDFromContext(ctx.Context)
	if !ok {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"authorization"}}
	}
	tokenUserID := fmt.Sprintf("%d", uid)

	tx.UserID = strings.TrimSpace(tx.UserID)
	tx.Type = strings.ToUpper(strings.TrimSpace(tx.Type))
	tx.Asset = strings.ToUpper(strings.TrimSpace(tx.Asset))
	tx.QuoteAsset = strings.ToUpper(strings.TrimSpace(tx.QuoteAsset))
	tx.FeeAsset = strings.ToUpper(strings.TrimSpace(tx.FeeAsset))
	if tx.Timestamp.IsZero() {
		tx.Timestamp = time.Now().UTC()
	}

	switch tx.Type {
	case "BUY", "SELL", "DEPOSIT", "WITHDRAWAL", "TRANSFER", "SPEND", "AIRDROP", "STAKE_REWARD", "MINING_REWARD", "SWAP":
	default:
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"type"}}
	}
	if tx.UserID != "" && tx.UserID != tokenUserID {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"user_id"}}
	}
	tx.UserID = tokenUserID
	if tx.ID == "" {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"id"}}
	}
	if tx.Asset == "" {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"asset"}}
	}
	amt := new(big.Rat)
	if _, ok := amt.SetString(tx.Amount); !ok || amt.Sign() <= 0 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"amount"}}
	}
	if tx.ValueInINRPaise <= 0 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"value_in_inr_paise"}}
	}

	// Fee rules:
	// - if fee > 0, fee_asset must be set AND fee_value_in_inr must be set
	fee := new(big.Rat)
	if tx.Fee != "" {
		if _, ok := fee.SetString(tx.Fee); !ok || fee.Sign() < 0 {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"fee"}}
		}
	}
	if fee.Sign() > 0 {
		if tx.FeeAsset == "" {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"fee_asset"}}
		}
		if tx.FeeValueInINRPaise <= 0 {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"fee_value_in_inr_paise"}}
		}
	}

	// Trade rules
	if tx.Type == "BUY" || tx.Type == "SELL" {
		price := new(big.Rat)
		if _, ok := price.SetString(tx.Price); !ok || price.Sign() <= 0 {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"price"}}
		}
	}

	// Normalize MVP "virtual types" into ledger-friendly legs.
	switch tx.Type {
	case "SPEND":
		// SPEND is treated like a SELL, but we keep Category/Description for reporting.
		tx.Category = "SPEND"
		tx.Type = "SELL"
		return h.ingest.enqueue(ctx, tx)
	case "AIRDROP", "STAKE_REWARD", "MINING_REWARD":
		// Income events are modeled as DEPOSIT-style inflows in ledger, with the
		// original type preserved for tax-service income bucketing.
		// Ledger can ingest these as asset INFLOW without INR leg.
		return h.ingest.enqueue(ctx, tx)
	case "SWAP":
		// SWAP is split into two linked legs:
		// - SELL leg: (asset, amount, value_in_inr)
		// - BUY leg:  (to_asset, to_amount, to_value_in_inr)
		toAmt := new(big.Rat)
		if tx.ToAsset == "" || tx.ToValueInINRPaise <= 0 || tx.ToAmount == "" {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"to_asset", "to_amount", "to_value_in_inr_paise"}}
		}
		if _, ok := toAmt.SetString(tx.ToAmount); !ok || toAmt.Sign() <= 0 {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"to_amount"}}
		}
		group := tx.GroupID
		if strings.TrimSpace(group) == "" {
			group = tx.ID
		}

		sell := tx
		sell.ID = tx.ID + ":sell"
		sell.GroupID = group
		sell.Category = "SWAP"
		sell.Type = "SELL"
		sell.QuoteAsset = "INR"
		sell.ValueNative = ""
		sell.Price = ""

		buy := tx
		buy.ID = tx.ID + ":buy"
		buy.GroupID = group
		buy.Category = "SWAP"
		buy.Type = "BUY"
		buy.Asset = strings.ToUpper(strings.TrimSpace(tx.ToAsset))
		buy.Amount = tx.ToAmount
		buy.ValueInINRPaise = tx.ToValueInINRPaise
		buy.QuoteAsset = "INR"
		buy.ValueNative = ""
		buy.Price = ""

		if _, err := h.ingest.enqueue(ctx, sell); err != nil {
			return nil, err
		}
		return h.ingest.enqueue(ctx, buy)
	default:
		return h.ingest.enqueue(ctx, tx)
	}
}


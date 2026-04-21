package handler

import (
	"strings"
	"time"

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

	tx.UserID = strings.TrimSpace(tx.UserID)
	tx.Type = strings.ToUpper(strings.TrimSpace(tx.Type))
	tx.Asset = strings.ToUpper(strings.TrimSpace(tx.Asset))
	tx.QuoteAsset = strings.ToUpper(strings.TrimSpace(tx.QuoteAsset))
	tx.FeeAsset = strings.ToUpper(strings.TrimSpace(tx.FeeAsset))
	if tx.Timestamp.IsZero() {
		tx.Timestamp = time.Now().UTC()
	}

	switch tx.Type {
	case "BUY", "SELL", "DEPOSIT", "WITHDRAWAL", "TRANSFER":
	default:
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"type"}}
	}
	if tx.UserID == "" {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"user_id"}}
	}
	if tx.ID == "" {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"id"}}
	}
	if tx.Asset == "" {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"asset"}}
	}
	if tx.Amount <= 0 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"amount"}}
	}
	if tx.ValueInINR <= 0 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"value_in_inr"}}
	}

	// Fee rules:
	// - if fee > 0, fee_asset must be set AND fee_value_in_inr must be set
	if tx.Fee > 0 {
		if tx.FeeAsset == "" {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"fee_asset"}}
		}
		if tx.FeeValueInINR <= 0 {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"fee_value_in_inr"}}
		}
	}

	// Trade rules
	if tx.Type == "BUY" || tx.Type == "SELL" {
		if tx.Price <= 0 {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"price"}}
		}
	}

	return h.ingest.enqueue(ctx, tx)
}


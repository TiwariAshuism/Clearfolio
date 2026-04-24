package handler

import (
	"log/slog"
	"fmt"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/normalizer"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/parser"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/service"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

type IngestHandler struct {
	repo      *repository.Repository
	eventPub  *events.JSONEventPublisher
	now       func() time.Time
	sourceTag string
	conv      normalizer.Converter
}

func NewIngestHandler(repo *repository.Repository, eventPub *events.JSONEventPublisher, conv normalizer.Converter) *IngestHandler {
	return &IngestHandler{
		repo:     repo,
		eventPub: eventPub,
		now:      func() time.Time { return time.Now().UTC() },
		conv:     conv,
	}
}

type binanceIngestRequest struct {
	ReferenceID string            `json:"reference_id,omitempty"`
	UserID      string            `json:"user_id"`
	FeeValueInINR string          `json:"fee_value_in_inr,omitempty"`
	Trade       parser.BinanceTrade `json:"trade"`
}

func requireUserID(ctx *gofr.Context) (string, error) {
	uid, ok := middleware.UserIDFromContext(ctx.Context)
	if !ok {
		return "", gofrhttp.ErrorMissingParam{Params: []string{"authorization"}}
	}
	return fmt.Sprintf("%d", uid), nil
}

func (h *IngestHandler) IngestBinanceTrade(ctx *gofr.Context) (interface{}, error) {
	var req binanceIngestRequest
	if err := ctx.Bind(&req); err != nil {
		return nil, err
	}

	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.UserID) != "" && strings.TrimSpace(req.UserID) != userID {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"user_id"}}
	}

	parsed, err := parser.ParseBinanceTrade(req.Trade, h.now())
	if err != nil {
		slog.Default().Warn("pipeline parse failed", "err", err, "source", "binance", "trace", ctx.GetCorrelationID())
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"trade"}}
	}
	if strings.TrimSpace(req.FeeValueInINR) != "" {
		v := strings.TrimSpace(req.FeeValueInINR)
		parsed.FeeValueInINR = &v
	}

	txNorm, err := normalizer.FromParsedTrade(userID, "binance", parsed, h.conv)
	if err != nil {
		_ = h.repo.AddFailure(ctx, reqIDPtr(req.ReferenceID), &userID, "binance", "normalize", err.Error(), req)
		_ = service.EnqueuePipelineFailed(ctx, h.repo, req.ReferenceID, service.PipelineFailedEvent{
			ReferenceID: req.ReferenceID,
			UserID:      userID,
			Source:      "binance",
			Stage:       "normalize",
			Error:       err.Error(),
			Payload:     req,
		})
		slog.Default().Error("pipeline normalize failed", "err", err, "source", "binance", "trace", ctx.GetCorrelationID())
		return nil, err
	}
	if req.ReferenceID != "" {
		txNorm.ID = req.ReferenceID
	}

	return h.enqueue(ctx, txNorm)
}

type csvIngestRequest struct {
	UserID string `json:"user_id"`
	CSV    string `json:"csv"`
}

// IngestCSV accepts a JSON body with `user_id` and `csv` (raw CSV string).
func (h *IngestHandler) IngestCSV(ctx *gofr.Context) (interface{}, error) {
	var req csvIngestRequest
	if err := ctx.Bind(&req); err != nil {
		return nil, err
	}

	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.UserID) != "" && strings.TrimSpace(req.UserID) != userID {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"user_id"}}
	}

	if strings.TrimSpace(req.CSV) == "" {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"csv"}}
	}

	rows, err := parser.ParseTradesCSV(strings.NewReader(req.CSV))
	if err != nil {
		slog.Default().Warn("pipeline csv parse failed", "err", err, "trace", ctx.GetCorrelationID())
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"csv"}}
	}

	queued := 0
	dupes := 0
	failed := 0

	for _, row := range rows {
		pt, err := parser.ParseBinanceTrade(parser.BinanceTrade{
			Symbol:     row.Symbol,
			Side:       row.Side,
			Price:      row.Price,
			Qty:        row.Qty,
			Commission: row.Fee,
			CommissionAsset: row.FeeAsset,
			OrderID:   row.OrderID,
			TradeID:   row.TradeID,
		}, row.Timestamp)
		if err != nil {
			failed++
			_ = h.repo.AddFailure(ctx, nil, &userID, "csv", "parse", err.Error(), row)
			_ = service.EnqueuePipelineFailed(ctx, h.repo, "", service.PipelineFailedEvent{
				UserID:  userID,
				Source:  "csv",
				Stage:   "parse",
				Error:   err.Error(),
				Payload: row,
			})
			continue
		}
		pt.FeeValueInINR = row.FeeValueInINR

		txNorm, err := normalizer.FromParsedTrade(userID, "csv", pt, h.conv)
		if err != nil {
			failed++
			_ = h.repo.AddFailure(ctx, nil, &userID, "csv", "normalize", err.Error(), row)
			_ = service.EnqueuePipelineFailed(ctx, h.repo, "", service.PipelineFailedEvent{
				UserID:  userID,
				Source:  "csv",
				Stage:   "normalize",
				Error:   err.Error(),
				Payload: row,
			})
			continue
		}

		resp, err := h.enqueue(ctx, txNorm)
		if err != nil {
			failed++
			slog.Default().Error("pipeline enqueue failed", "err", err, "trace", ctx.GetCorrelationID())
			continue
		}
		m, ok := resp.(map[string]any)
		if ok {
			if s, _ := m["status"].(string); s == "duplicate" {
				dupes++
				continue
			}
		}
		queued++
	}

	return map[string]any{
		"status": "ok",
		"queued": queued,
		"dupes":  dupes,
		"failed": failed,
	}, nil
}

func reqIDPtr(v string) *string {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	return &v
}

func (h *IngestHandler) enqueue(ctx *gofr.Context, tx model.NormalizedTransaction) (interface{}, error) {
	// Store immutable raw record for audit/replay.
	dbtx, err := h.repo.BeginTx(ctx)
	if err == nil {
		_ = h.repo.AddRawRecord(ctx, dbtx, tx.ID, &tx.UserID, tx.Source, tx)
		_ = dbtx.Commit(ctx)
	}

	status, err := service.EnqueueTransaction(ctx, h.repo, h.eventPub, tx)
	if err != nil {
		_ = h.repo.AddFailure(ctx, &tx.ID, &tx.UserID, tx.Source, "enqueue", err.Error(), tx)
		return nil, err
	}
	if status == "conflict" {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"reference_id_conflict"}}
	}
	return map[string]any{"status": status, "id": tx.ID}, nil
}


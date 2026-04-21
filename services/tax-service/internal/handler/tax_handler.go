package handler

import (
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/calculator"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/rules"
	"github.com/jackc/pgx/v5"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

type TaxHandler struct {
	repo  *repository.TaxRepository
	rules *rules.IndiaVDA
}

func NewTaxHandler(repo *repository.TaxRepository, ruleEngine *rules.IndiaVDA) *TaxHandler {
	return &TaxHandler{repo: repo, rules: ruleEngine}
}

func (h *TaxHandler) requireUserID(ctx *gofr.Context) (string, error) {
	uid, ok := middleware.UserIDFromContext(ctx.Context)
	if !ok {
		return "", gofrhttp.ErrorMissingParam{Params: []string{"authorization"}}
	}
	return fmt.Sprintf("%d", uid), nil
}

type recomputeRequest struct {
	UserID string `json:"user_id,omitempty"`
}

func (h *TaxHandler) RecomputeUser(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	var req recomputeRequest
	_ = ctx.Bind(&req)
	if req.UserID != "" && req.UserID != userID {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"user_id"}}
	}

	trades, err := h.repo.ListLedgerTrades(ctx, userID)
	if err != nil {
		return nil, err
	}

	dbtx, err := h.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = dbtx.Rollback(ctx) }()

	if err := h.repo.WithUserLock(ctx, dbtx, userID); err != nil {
		return nil, err
	}

	if err := h.repo.DeleteUserTaxState(ctx, dbtx, userID); err != nil {
		return nil, err
	}

	engine := calculator.NewFIFOEngine()

	var realized int
	var unmatched int

	for _, t := range trades {
		qty := new(big.Rat)
		if _, ok := qty.SetString(t.QtyText); !ok || qty.Sign() <= 0 {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"ledger.amount"}}
		}
		valuePaise, err := repository.INRStringToPaise(t.ValueINRText)
		if err != nil {
			return nil, err
		}
		feePaise, err := repository.INRStringToPaise(t.FeeINRText)
		if err != nil {
			return nil, err
		}

		var typ calculator.LedgerEntryType
		switch t.Kind {
		case "BUY":
			typ = calculator.LedgerEntryBuy
			valuePaise += feePaise
			feePaise = 0
		case "SELL":
			typ = calculator.LedgerEntrySell
		default:
			continue
		}

		entry := calculator.LedgerEntry{
			ID:            t.EntryID,
			UserID:        userID,
			Type:          typ,
			Asset:         t.Asset,
			Amount:        qty,
			ValueINRPaise: valuePaise,
			FeeINRPaise:   feePaise,
			Timestamp:     t.OccurredAt.UTC(),
		}

		matches, um, err := engine.ApplyEntry(entry)
		if err != nil {
			return nil, err
		}
		unmatched += len(um)

		for _, m := range matches {
			res := h.rules.Compute(m.ProfitINRPaise, m.ProceedsINRPaise)
			if err := h.repo.InsertRealizedGain(ctx, dbtx, repository.RealizedGainInsert{
				UserID:         userID,
				Asset:          m.Asset,
				SellEntryID:    m.SellEntryID,
				BuyEntryID:     m.BuyEntryID,
				MatchedQtyText: m.Quantity.FloatString(18),
				ProceedsPaise:  m.ProceedsINRPaise,
				CostPaise:      m.CostINRPaise,
				FeePaise:       m.FeeINRPaise,
				ProfitPaise:    m.ProfitINRPaise,
				SellOccurredAt: m.SellTimestamp,
				BuyOccurredAt:  m.BuyTimestamp,
				TaxPaise:       res.TaxPaise,
				TDSPaise:       res.TDSPaise,
			}); err != nil {
				return nil, err
			}
			realized++
		}
	}

	// Persist open lots per asset.
	for _, asset := range engine.Assets() {
		lots := engine.Lots(asset)
		rows := make([]repository.OpenLotRow, 0, len(lots))
		for _, l := range lots {
			rows = append(rows, repository.OpenLotRow{
				BuyEntryID:        l.EntryID,
				Asset:             asset,
				BuyOccurredAt:     l.Timestamp.UTC(),
				QtyRemainingText:  l.QuantityRem.FloatString(18),
				CostRemainingPaise: l.CostRemINRPaise,
			})
		}
		if err := h.repo.ReplaceOpenLots(ctx, dbtx, userID, asset, rows); err != nil {
			return nil, err
		}
	}

	if err := dbtx.Commit(ctx); err != nil {
		return nil, err
	}

	return map[string]any{
		"status":         "ok",
		"realized_rows":  realized,
		"unmatched_sells": unmatched,
	}, nil
}

func (h *TaxHandler) YearlySummary(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}
	yearRaw := ctx.Param("year")
	if yearRaw == "" {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"year"}}
	}
	var year int
	if _, err := fmt.Sscanf(yearRaw, "%d", &year); err != nil || year < 2000 || year > 2100 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"year"}}
	}
	row, err := h.repo.YearlySummary(ctx, userID, year)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"year":             year,
		"total_proceeds":   row.ProceedsPaise,
		"total_profit":     row.ProfitPaise,
		"total_tax":        row.TaxPaise,
		"total_tds":        row.TDSPaise,
		"currency":         "INR_PAISE",
		"sell_year_basis":  true,
	}, nil
}

func (h *TaxHandler) MonthlySummary(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}
	yearRaw := ctx.Param("year")
	if yearRaw == "" {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"year"}}
	}
	var year int
	if _, err := fmt.Sscanf(yearRaw, "%d", &year); err != nil || year < 2000 || year > 2100 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"year"}}
	}
	rows, err := h.repo.MonthlySummary(ctx, userID, year)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"month_start":   r.PeriodStart.Format("2006-01-02"),
			"proceeds":      r.ProceedsPaise,
			"profit":        r.ProfitPaise,
			"tax":           r.TaxPaise,
			"tds":           r.TDSPaise,
			"currency":      "INR_PAISE",
		})
	}
	return map[string]any{
		"year":    year,
		"months":  out,
	}, nil
}

func (h *TaxHandler) ListRealized(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}
	limitRaw := ctx.Param("limit")
	limit := 100
	if limitRaw != "" {
		_, _ = fmt.Sscanf(limitRaw, "%d", &limit)
	}
	rows, err := h.repo.ListRealized(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": rows}, nil
}

func (h *TaxHandler) ListUnmatched(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}
	limitRaw := ctx.Param("limit")
	limit := 100
	if limitRaw != "" {
		_, _ = fmt.Sscanf(limitRaw, "%d", &limit)
	}
	rows, err := h.repo.ListUnmatched(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": rows}, nil
}

func (h *TaxHandler) WhatIf(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}
	asset := ctx.Param("asset")
	amountRaw := ctx.Param("amount")
	valueRaw := ctx.Param("value_in_inr")

	if asset == "" || amountRaw == "" || valueRaw == "" {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"asset", "amount", "value_in_inr"}}
	}

	qty := new(big.Rat)
	if _, ok := qty.SetString(amountRaw); !ok || qty.Sign() <= 0 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"amount"}}
	}

	valuePaise, err := repository.INRStringToPaise(valueRaw)
	if err != nil {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"value_in_inr"}}
	}

	openLots, err := h.repo.ListOpenLots(ctx, userID, asset)
	if err != nil {
		return nil, err
	}

	engine := calculator.NewFIFOEngine()
	engine.SetLots(asset, openLotRowsToLots(openLots))

	matches, unmatched, err := engine.ApplyEntry(calculator.LedgerEntry{
		ID:            fmt.Sprintf("what-if:%d", time.Now().UnixNano()),
		UserID:        userID,
		Type:          calculator.LedgerEntrySell,
		Asset:         asset,
		Amount:        qty,
		ValueINRPaise: valuePaise,
		FeeINRPaise:   0,
		Timestamp:     time.Now().UTC(),
	})
	if err != nil {
		return nil, err
	}
	if len(unmatched) > 0 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"amount"}}
	}

	var profit int64
	var tax int64
	var tds int64
	for _, m := range matches {
		profit += m.ProfitINRPaise
		res := h.rules.Compute(m.ProfitINRPaise, m.ProceedsINRPaise)
		tax += res.TaxPaise
		tds += res.TDSPaise
	}

	return map[string]any{
		"asset":      asset,
		"amount":     amountRaw,
		"proceeds":   valuePaise,
		"profit":     profit,
		"tax":        tax,
		"tds":        tds,
		"currency":   "INR_PAISE",
	}, nil
}

func openLotRowsToLots(rows []repository.OpenLotRow) []*calculator.BuyLot {
	out := make([]*calculator.BuyLot, 0, len(rows))
	for _, r := range rows {
		q := new(big.Rat)
		if _, ok := q.SetString(r.QtyRemainingText); !ok || q.Sign() <= 0 {
			continue
		}
		out = append(out, &calculator.BuyLot{
			EntryID:        r.BuyEntryID,
			Timestamp:      r.BuyOccurredAt,
			QuantityRem:    q,
			CostRemINRPaise: r.CostRemainingPaise,
		})
	}
	return out
}

var _ = errors.New
var _ = pgx.ErrNoRows


package handler

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/calculator"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/cache"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/rules"
	"github.com/ashutoshkumar/crypto-app/shared/utils"
	"github.com/jackc/pgx/v5"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
	gofrresponse "gofr.dev/pkg/gofr/http/response"
)

type TaxHandler struct {
	repo  *repository.TaxRepository
	rules *rules.IndiaVDA
	cache *cache.SummaryCache

	// ScheduleVDAIncludeLossRows controls whether Schedule VDA exports include
	// rows with negative profit. Default true to preserve existing behavior.
	ScheduleVDAIncludeLossRows bool

	// DeductSellFee controls whether SELL-side fees reduce profit in FIFO matches.
	DeductSellFee bool
}

func NewTaxHandler(repo *repository.TaxRepository, ruleEngine *rules.IndiaVDA, summaryCache *cache.SummaryCache) *TaxHandler {
	return &TaxHandler{
		repo: repo, rules: ruleEngine,
		cache: summaryCache,
		ScheduleVDAIncludeLossRows: true,
		DeductSellFee:              true,
	}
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

func isIncomeEventType(kind string) bool {
	switch kind {
	case string(repository.IncomeEventAirdrop), string(repository.IncomeEventStakeReward), string(repository.IncomeEventMiningReward):
		return true
	default:
		return false
	}
}

func ledgerTradeToEntry(userID string, t repository.LedgerTrade) (calculator.LedgerEntry, error) {
	qty := new(big.Rat)
	if _, ok := qty.SetString(t.QtyText); !ok || qty.Sign() <= 0 {
		return calculator.LedgerEntry{}, gofrhttp.ErrorInvalidParam{Params: []string{"ledger.amount"}}
	}
	valuePaise, err := repository.INRStringToPaise(t.ValueINRText)
	if err != nil {
		return calculator.LedgerEntry{}, err
	}
	feePaise, err := repository.INRStringToPaise(t.FeeINRText)
	if err != nil {
		return calculator.LedgerEntry{}, err
	}

	var typ calculator.LedgerEntryType
	switch t.Kind {
	case "BUY":
		typ = calculator.LedgerEntryBuy
		// Policy: BUY-side fees are treated as acquisition costs and included
		// in cost basis for 115BBH gain computation.
		if feePaise > 0 {
			valuePaise += feePaise
		}
	case "SELL":
		typ = calculator.LedgerEntrySell
	default:
		return calculator.LedgerEntry{}, gofrhttp.ErrorInvalidParam{Params: []string{"ledger.kind"}}
	}

	return calculator.LedgerEntry{
		ID:            t.EntryID,
		UserID:        userID,
		Type:          typ,
		Asset:         t.Asset,
		Source:        t.Source,
		Amount:        qty,
		ValueINRPaise: valuePaise,
		FeeINRPaise:   feePaise,
		Timestamp:     t.OccurredAt.UTC(),
	}, nil
}

func (h *TaxHandler) RecomputeUser(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	var req recomputeRequest
	_ = ctx.Bind(&req)

	target := userID
	if role, ok := middleware.BearerRoleFromContext(ctx.Context); ok &&
		utils.IsAdminRole(role) && strings.TrimSpace(req.UserID) != "" {
		target = strings.TrimSpace(req.UserID)
	} else if strings.TrimSpace(req.UserID) != "" && strings.TrimSpace(req.UserID) != userID {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"user_id"}}
	}

	realized, unmatched, err := h.RecomputeUserInternal(ctx.Context, target)
	if err != nil {
		return nil, err
	}

	if h.cache != nil {
		h.cache.InvalidateUser(ctx.Context, target)
	}

	return map[string]any{
		"status":          "ok",
		"realized_rows":   realized,
		"unmatched_sells": unmatched,
	}, nil
}

// RecomputeUserInternal performs a full deterministic recompute for a user.
//
// This is separated from the HTTP handler so it can be reused by integration
// tests and other internal callers.
func (h *TaxHandler) RecomputeUserInternal(ctx context.Context, userID string) (int, int, error) {
	trades, err := h.repo.ListLedgerTrades(ctx, userID)
	if err != nil {
		return 0, 0, err
	}

	dbtx, err := h.repo.BeginTx(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = dbtx.Rollback(ctx) }()

	if err := h.repo.WithUserLock(ctx, dbtx, userID); err != nil {
		return 0, 0, err
	}

	if err := h.repo.DeleteUserTaxState(ctx, dbtx, userID); err != nil {
		return 0, 0, err
	}

	engine := calculator.NewFIFOEngineWithConfig(calculator.FIFOConfig{
		DeductSellFee: h.DeductSellFee,
	})

	var realized int
	var unmatched int

	// Track FY proceeds so TDS threshold logic is computed deterministically
	// during full recompute.
	fyProceeds := make(map[time.Time]int64)

	for _, t := range trades {
		entry, err := ledgerTradeToEntry(userID, t)
		if err != nil {
			var invalid gofrhttp.ErrorInvalidParam
			if errors.As(err, &invalid) {
				continue
			}
			return 0, 0, err
		}

		if isIncomeEventType(t.TransactionType) {
			if err := h.repo.InsertIncomeEvent(ctx, dbtx, repository.IncomeEventInsert{
				UserID:      userID,
				EventType:   repository.IncomeEventType(t.TransactionType),
				Asset:       t.Asset,
				QtyText:     t.QtyText,
				FMVPaise:    entry.ValueINRPaise,
				OccurredAt:  t.OccurredAt.UTC(),
				ReferenceID: t.EntryID,
				Source:      optionalStringPtr(t.Source),
			}); err != nil {
				return 0, 0, err
			}
		}

		matches, um, err := engine.ApplyEntry(entry)
		if err != nil {
			return 0, 0, err
		}
		unmatched += len(um)

		// Persist unmatched sells for reporting and for correct prior-proceeds
		// lookups in incremental-mode logic.
		if entry.Type == calculator.LedgerEntrySell && t.IsTaxable && len(um) > 0 {
			for _, u := range um {
				if err := h.repo.InsertUnmatchedSell(ctx, dbtx, repository.UnmatchedSellInsert{
					UserID:        u.UserID,
					Asset:         u.Asset,
					SellEntryID:   u.SellEntryID,
					OccurredAt:    u.Timestamp,
					QtyText:       u.Quantity.FloatString(18),
					ProceedsPaise: u.ProceedsINRPaise,
					FeePaise:      u.FeeINRPaise,
				}); err != nil {
					return 0, 0, err
				}
			}
		}

		// Determine total TDS for this SELL (thresholded policy), then allocate
		// proportionally across realized matches.
		var sellTDSTotal int64
		var tdsRemaining int64
		if entry.Type == calculator.LedgerEntrySell && entry.ValueINRPaise > 0 {
			fyStart := rules.FinancialYearStartUTC(entry.Timestamp)
			prior := fyProceeds[fyStart]
			sellTDSTotal = h.rules.ComputeTDS(prior, entry.ValueINRPaise)
			tdsRemaining = sellTDSTotal
			fyProceeds[fyStart] = prior + entry.ValueINRPaise
		}

		// Non-taxable withdrawals consume lots but do not create realized gains.
		if entry.Type == calculator.LedgerEntrySell && !t.IsTaxable {
			if len(um) > 0 {
				return 0, 0, repository.ErrNotEnoughHoldings
			}
			continue
		}

		for i, m := range matches {
			tax := h.rules.ComputeTax(m.ProfitINRPaise)

			var tds int64
			if sellTDSTotal > 0 {
				if i == len(matches)-1 {
					tds = tdsRemaining
				} else if entry.ValueINRPaise > 0 {
					tds = (sellTDSTotal*m.ProceedsINRPaise + entry.ValueINRPaise/2) / entry.ValueINRPaise
					if tds > tdsRemaining {
						tds = tdsRemaining
					}
				}
				tdsRemaining -= tds
			}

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
				TaxPaise:       tax,
				TDSPaise:       tds,
			}); err != nil {
				return 0, 0, err
			}

			// Maintain cached summaries by SELL year/month (to match incremental).
			if err := h.repo.AddToSummary(
				ctx, dbtx, userID, m.SellTimestamp,
				m.ProceedsINRPaise, m.ProfitINRPaise, tax, tds,
			); err != nil {
				return 0, 0, err
			}

			if t.IsTaxable {
				realized++
			}
		}
	}

	// Persist open lots per (asset, source).
	for _, as := range engine.AssetSources() {
		lots := engine.Lots(as.Asset, as.Source)
		rows := make([]repository.OpenLotRow, 0, len(lots))
		for _, l := range lots {
			rows = append(rows, repository.OpenLotRow{
				BuyEntryID:         l.EntryID,
				Asset:              as.Asset,
				LotSource:          l.Source,
				BuyOccurredAt:      l.Timestamp.UTC(),
				QtyRemainingText:   l.QuantityRem.FloatString(18),
				CostRemainingPaise: l.CostRemINRPaise,
			})
		}
		if err := h.repo.ReplaceOpenLots(ctx, dbtx, userID, as.Asset, as.Source, rows); err != nil {
			return 0, 0, err
		}
	}

	if err := dbtx.Commit(ctx); err != nil {
		return 0, 0, err
	}

	return realized, unmatched, nil
}

func optionalStringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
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
	basis := ctx.Param("basis")
	if basis == "" {
		basis = "fy"
	}
	var year int
	if _, err := fmt.Sscanf(yearRaw, "%d", &year); err != nil || year < 2000 || year > 2100 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"year"}}
	}

	var from time.Time
	var to time.Time
	switch basis {
	case "calendar":
		from = time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
		to = time.Date(year+1, time.January, 1, 0, 0, 0, 0, time.UTC)
	case "fy":
		from = time.Date(year, time.April, 1, 0, 0, 0, 0, time.UTC)
		to = time.Date(year+1, time.April, 1, 0, 0, 0, 0, time.UTC)
	default:
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"basis"}}
	}

	if h.cache != nil {
		if cached, ok := h.cache.Get(ctx, userID, "yearly", year, basis); ok {
			return cached, nil
		}
	}

	row, err := h.repo.SummaryInRange(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}

	payload := map[string]any{
		"year":             year,
		"basis":            basis,
		"from":             from.Format("2006-01-02"),
		"to":               to.Add(-time.Nanosecond).Format("2006-01-02"),
		"total_proceeds":   row.ProceedsPaise,
		"total_profit":     row.ProfitPaise,
		"total_tax":        row.TaxPaise,
		"total_tds":        row.TDSPaise,
		"currency":         "INR_PAISE",
	}

	if h.cache != nil {
		h.cache.Set(ctx, userID, "yearly", year, basis, payload)
	}

	return payload, nil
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
	basis := ctx.Param("basis")
	if basis == "" {
		basis = "fy"
	}
	var year int
	if _, err := fmt.Sscanf(yearRaw, "%d", &year); err != nil || year < 2000 || year > 2100 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"year"}}
	}

	var from time.Time
	var to time.Time
	switch basis {
	case "calendar":
		from = time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
		to = time.Date(year+1, time.January, 1, 0, 0, 0, 0, time.UTC)
	case "fy":
		from = time.Date(year, time.April, 1, 0, 0, 0, 0, time.UTC)
		to = time.Date(year+1, time.April, 1, 0, 0, 0, 0, time.UTC)
	default:
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"basis"}}
	}

	if h.cache != nil {
		if cached, ok := h.cache.Get(ctx, userID, "monthly", year, basis); ok {
			return cached, nil
		}
	}

	rows, err := h.repo.MonthlySummaryInRange(ctx, userID, from, to)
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
	payload := map[string]any{
		"year":    year,
		"basis":   basis,
		"from":    from.Format("2006-01-02"),
		"to":      to.Add(-time.Nanosecond).Format("2006-01-02"),
		"months":  out,
	}

	if h.cache != nil {
		h.cache.Set(ctx, userID, "monthly", year, basis, payload)
	}

	return payload, nil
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

func (h *TaxHandler) RawRecords(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	referenceID := strings.TrimSpace(ctx.Param("reference_id"))
	source := strings.TrimSpace(ctx.Param("source"))

	limitRaw := ctx.Param("limit")
	limit := 100
	if limitRaw != "" {
		_, _ = fmt.Sscanf(limitRaw, "%d", &limit)
	}

	rows, err := h.repo.ListRawRecords(ctx, repository.RawRecordFilter{
		UserID:       userID,
		ReferenceID:  referenceID,
		Source:       source,
		Limit:        limit,
	})
	if err != nil {
		return nil, err
	}

	return map[string]any{"items": rows}, nil
}

type importTDSRequest struct {
	Items []struct {
		SellEntryID string     `json:"sell_entry_id"`
		TDSPaise    int64      `json:"tds_inr_paise"`
		DeductedAt  *time.Time `json:"deducted_at,omitempty"`
		Source      string     `json:"source,omitempty"`
	} `json:"items"`
}

func (h *TaxHandler) ImportTDS(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	var req importTDSRequest
	if err := ctx.Bind(&req); err != nil {
		return nil, err
	}
	if len(req.Items) == 0 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"items"}}
	}

	dbtx, err := h.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = dbtx.Rollback(ctx) }()

	if err := h.repo.WithUserLock(ctx, dbtx, userID); err != nil {
		return nil, err
	}

	var upserted int
	for _, it := range req.Items {
		if strings.TrimSpace(it.SellEntryID) == "" || it.TDSPaise < 0 {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"items"}}
		}
		var src *string
		if strings.TrimSpace(it.Source) != "" {
			s := strings.TrimSpace(it.Source)
			src = &s
		}
		if err := h.repo.UpsertTDSDeduction(ctx, dbtx, repository.TDSDeductionUpsert{
			UserID:      userID,
			SellEntryID: strings.TrimSpace(it.SellEntryID),
			TDSPaise:    it.TDSPaise,
			DeductedAt:  it.DeductedAt,
			Source:      src,
		}); err != nil {
			return nil, err
		}
		upserted++
	}

	if err := dbtx.Commit(ctx); err != nil {
		return nil, err
	}

	return map[string]any{
		"status":   "ok",
		"upserted": upserted,
	}, nil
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

func (h *TaxHandler) ScheduleVDA(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	fyRaw := ctx.Param("fy")
	if fyRaw == "" {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"fy"}}
	}
	var fy int
	if _, err := fmt.Sscanf(fyRaw, "%d", &fy); err != nil || fy < 2000 || fy > 2100 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"fy"}}
	}

	// FY means Apr 1 fy -> Apr 1 fy+1 (UTC).
	from := time.Date(fy, time.April, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(fy+1, time.April, 1, 0, 0, 0, 0, time.UTC)

	rows, err := h.repo.ListScheduleVDAInRange(ctx, userID, from, to, 10_000)
	if err != nil {
		return nil, err
	}

	if !h.ScheduleVDAIncludeLossRows {
		filtered := make([]repository.ScheduleVDARow, 0, len(rows))
		for _, r := range rows {
			if r.ProfitPaise < 0 {
				continue
			}
			filtered = append(filtered, r)
		}
		rows = filtered
	}

	format := ctx.Param("format")
	items := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		items = append(items, scheduleVDAItem(r))
	}

	if format == "csv" {
		return buildScheduleVDAFile(rows)
	}

	return map[string]any{
		"schema_version": "v1",
		"format":         "json",
		"fy":       fy,
		"from":     from.Format("2006-01-02"),
		"to":       to.Add(-time.Nanosecond).Format("2006-01-02"),
		"currency": "INR_PAISE",
		"items":    items,
	}, nil
}

func scheduleVDAItem(r repository.ScheduleVDARow) map[string]any {
	var actual any = nil
	var delta any = nil
	if r.ActualTDSPaise != nil {
		actual = *r.ActualTDSPaise
		delta = *r.ActualTDSPaise - r.TDSPaise
	}
	return map[string]any{
		"date_of_acquisition":   r.BuyOccurredAt.UTC().Format("2006-01-02"),
		"date_of_transfer":      r.SellOccurredAt.UTC().Format("2006-01-02"),
		"asset":                 r.Asset,
		"qty":                   r.MatchedQtyText,
		"proceeds_inr_paise":    r.ProceedsPaise,
		"cost_inr_paise":        r.CostPaise,
		"fee_inr_paise":         r.FeePaise,
		"gain_inr_paise":        r.ProfitPaise,
		"tax_inr_paise":         r.TaxPaise,
		"tds_inr_paise":         r.TDSPaise,
		"actual_tds_inr_paise":  actual,
		"tds_delta_inr_paise":   delta,
		"sell_tx_id":            r.SellEntryID,
		"buy_tx_id":             r.BuyEntryID,
		"sell_source":           r.SellSource,
		"buy_source":            r.BuySource,
		"sell_counterparty":     r.SellCounterparty,
		"buy_counterparty":      r.BuyCounterparty,
		"sell_group_id":         r.SellGroupID,
		"buy_group_id":          r.BuyGroupID,
		"sell_order_id":         r.SellOrderID,
		"buy_order_id":          r.BuyOrderID,
		"sell_trade_id":         r.SellTradeID,
		"buy_trade_id":          r.BuyTradeID,
		"sell_transaction_type": r.SellTransactionType,
		"buy_transaction_type":  r.BuyTransactionType,
	}
}

func buildScheduleVDAFile(rows []repository.ScheduleVDARow) (interface{}, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{
		"date_of_acquisition",
		"date_of_transfer",
		"asset",
		"qty",
		"proceeds_inr_paise",
		"cost_inr_paise",
		"fee_inr_paise",
		"gain_inr_paise",
		"tax_inr_paise",
		"tds_inr_paise",
		"actual_tds_inr_paise",
		"tds_delta_inr_paise",
		"sell_tx_id",
		"buy_tx_id",
		"sell_source",
		"buy_source",
		"sell_counterparty",
		"buy_counterparty",
		"sell_group_id",
		"buy_group_id",
		"sell_order_id",
		"buy_order_id",
		"sell_trade_id",
		"buy_trade_id",
		"sell_transaction_type",
		"buy_transaction_type",
	}); err != nil {
		return nil, err
	}
	for _, r := range rows {
		actualTDS := ""
		tdsDelta := ""
		if r.ActualTDSPaise != nil {
			actualTDS = fmt.Sprintf("%d", *r.ActualTDSPaise)
			tdsDelta = fmt.Sprintf("%d", *r.ActualTDSPaise-r.TDSPaise)
		}
		if err := w.Write([]string{
			r.BuyOccurredAt.UTC().Format("2006-01-02"),
			r.SellOccurredAt.UTC().Format("2006-01-02"),
			r.Asset,
			r.MatchedQtyText,
			fmt.Sprintf("%d", r.ProceedsPaise),
			fmt.Sprintf("%d", r.CostPaise),
			fmt.Sprintf("%d", r.FeePaise),
			fmt.Sprintf("%d", r.ProfitPaise),
			fmt.Sprintf("%d", r.TaxPaise),
			fmt.Sprintf("%d", r.TDSPaise),
			actualTDS,
			tdsDelta,
			r.SellEntryID,
			r.BuyEntryID,
			r.SellSource,
			r.BuySource,
			r.SellCounterparty,
			r.BuyCounterparty,
			r.SellGroupID,
			r.BuyGroupID,
			r.SellOrderID,
			r.BuyOrderID,
			r.SellTradeID,
			r.BuyTradeID,
			r.SellTransactionType,
			r.BuyTransactionType,
		}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}

	return gofrresponse.File{
		Content:     buf.Bytes(),
		ContentType: "text/csv",
	}, nil
}

func (h *TaxHandler) IncomeEvents(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	fyRaw := ctx.Param("fy")
	if fyRaw == "" {
		return nil, gofrhttp.ErrorMissingParam{Params: []string{"fy"}}
	}
	var fy int
	if _, err := fmt.Sscanf(fyRaw, "%d", &fy); err != nil || fy < 2000 || fy > 2100 {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"fy"}}
	}
	from := time.Date(fy, time.April, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(fy+1, time.April, 1, 0, 0, 0, 0, time.UTC)

	rows, err := h.repo.ListIncomeEventsInRange(ctx, userID, from, to, 10_000)
	if err != nil {
		return nil, err
	}

	items := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		items = append(items, map[string]any{
			"type":              r.EventType,
			"asset":             r.Asset,
			"qty":               r.QtyText,
			"fmv_inr_paise":     r.FMVPaise,
			"occurred_at":       r.OccurredAt.UTC().Format(time.RFC3339Nano),
			"reference_id":      r.ReferenceID,
			"group_id":          r.GroupID,
			"source":            r.Source,
			"currency":          "INR_PAISE",
		})
	}

	return map[string]any{
		"fy":    fy,
		"from":  from.Format("2006-01-02"),
		"to":    to.Add(-time.Nanosecond).Format("2006-01-02"),
		"items": items,
	}, nil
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

	openLots, err := h.repo.ListOpenLots(ctx, userID, asset, "")
	if err != nil {
		return nil, err
	}

	engine := calculator.NewFIFOEngineWithConfig(calculator.FIFOConfig{
		DeductSellFee: h.DeductSellFee,
	})
	engine.SetLots(asset, "", openLotRowsToLots(openLots))

	matches, unmatched, err := engine.ApplyEntry(calculator.LedgerEntry{
		ID:            fmt.Sprintf("what-if:%d", time.Now().UnixNano()),
		UserID:        userID,
		Type:          calculator.LedgerEntrySell,
		Asset:         asset,
		Source:        "",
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
		tax += h.rules.ComputeTax(m.ProfitINRPaise)
	}

	now := time.Now().UTC()
	fyStart := rules.FinancialYearStartUTC(now)
	prior, err := h.repo.SumFYProceedsBeforeNoTx(ctx, userID, fyStart, now)
	if err != nil {
		return nil, err
	}
	tds = h.rules.ComputeTDS(prior, valuePaise)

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


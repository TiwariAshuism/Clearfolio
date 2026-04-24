package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/cache"
	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/middleware"
	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/repository/ledgersql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"gofr.dev/pkg/gofr"
	gofrhttp "gofr.dev/pkg/gofr/http"
)

type LedgerHandler struct {
	repo  *repository.LedgerRepository
	books *cache.BooksCache
}

func NewLedgerHandler(repo *repository.LedgerRepository, booksCache *cache.BooksCache) *LedgerHandler {
	return &LedgerHandler{repo: repo, books: booksCache}
}

func toHTTPError(err error, entity string, entityID string) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return gofrhttp.ErrorEntityNotFound{Name: entity, Value: entityID}
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		// 23505 = unique_violation
		if pgErr.Code == "23505" {
			return gofrhttp.ErrorEntityAlreadyExist{}
		}
	}

	return err
}

func numericToFloat32(n pgtype.Numeric) (float32, error) {
	v, err := n.Float64Value()
	if err != nil {
		return 0, err
	}
	if !v.Valid {
		return 0, nil
	}
	return float32(v.Float64), nil
}

func (h *LedgerHandler) requireUserID(ctx *gofr.Context) (uint64, error) {
	userID, ok := middleware.UserIDFromContext(ctx.Context)
	if !ok {
		return 0, gofrhttp.ErrorMissingParam{Params: []string{"authorization"}}
	}
	return userID, nil
}

type IngestTransactionRequest struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	Type               string    `json:"type"`
	Asset              string    `json:"asset"`
	Amount             string    `json:"amount"`
	Price              string    `json:"price,omitempty"`
	ValueInINRPaise    int64     `json:"value_in_inr_paise"`
	Fee                string    `json:"fee,omitempty"`
	FeeAsset           string    `json:"fee_asset"`
	FeeValueInINRPaise int64     `json:"fee_value_in_inr_paise,omitempty"`
	Timestamp          time.Time `json:"timestamp"`
}

func (h *LedgerHandler) IngestTransaction(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	var req IngestTransactionRequest
	if err := ctx.Bind(&req); err != nil {
		return nil, err
	}

	tokenUserID := fmt.Sprintf("%d", userID)
	if req.UserID != "" && req.UserID != tokenUserID {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"user_id"}}
	}

	tx, err := h.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := h.repo.IngestTransaction(ctx, tx, repository.IngestTransactionInput{
		ID:               req.ID,
		UserID:           tokenUserID,
		Type:             req.Type,
		Asset:            req.Asset,
		AmountText:       req.Amount,
		PriceText:        req.Price,
		ValueINRPaise:    req.ValueInINRPaise,
		FeeText:          req.Fee,
		FeeAsset:         req.FeeAsset,
		FeeValueINRPaise: req.FeeValueInINRPaise,
		Timestamp:        req.Timestamp,
	}); err != nil {
		if errors.Is(err, repository.ErrInvalidTransaction) {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"payload"}}
		}
		return nil, toHTTPError(err, "ledger_entries", req.ID)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	if h.books != nil {
		h.books.InvalidateUser(ctx, fmt.Sprintf("%d", userID))
	}

	return map[string]any{"status": "ok"}, nil
}

type TimelineEntry struct {
	ID          string    `json:"id"`
	EntryType   string    `json:"entry_type"`
	Asset       string    `json:"asset"`
	Amount      float32   `json:"amount"`
	ValueInINR  *float32  `json:"value_in_inr,omitempty"`
	ReferenceID string    `json:"reference_id"`
	GroupID     string    `json:"group_id"`
	OccurredAt  time.Time `json:"occurred_at"`
	CreatedAt   time.Time `json:"created_at"`
}

type TimelineGroup struct {
	GroupID     string          `json:"group_id"`
	ReferenceID string          `json:"reference_id"`
	OccurredAt  time.Time       `json:"occurred_at"`
	Entries     []TimelineEntry `json:"entries"`
}

func groupTimeline(items []TimelineEntry) []TimelineGroup {
	m := map[string]*TimelineGroup{}
	for _, e := range items {
		g, ok := m[e.GroupID]
		if !ok {
			g = &TimelineGroup{
				GroupID:     e.GroupID,
				ReferenceID: e.ReferenceID,
				OccurredAt:  e.OccurredAt,
				Entries:     []TimelineEntry{},
			}
			m[e.GroupID] = g
		}
		g.Entries = append(g.Entries, e)
		if e.OccurredAt.After(g.OccurredAt) {
			g.OccurredAt = e.OccurredAt
		}
	}

	out := make([]TimelineGroup, 0, len(m))
	for _, g := range m {
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OccurredAt.After(out[j].OccurredAt) })
	return out
}

func (h *LedgerHandler) Timeline(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	fromRaw := ctx.Param("from")
	toRaw := ctx.Param("to")
	userIDStr := fmt.Sprintf("%d", userID)
	var items []ledgersql.LedgerEntry
	if fromRaw != "" && toRaw != "" {
		from, err := time.Parse(time.RFC3339, fromRaw)
		if err != nil {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"from"}}
		}
		to, err := time.Parse(time.RFC3339, toRaw)
		if err != nil {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"to"}}
		}
		if !to.After(from) {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"range"}}
		}
		recs, err := h.repo.TimelineByUserIDAndRange(ctx, userIDStr, from, to)
		if err != nil {
			return nil, err
		}
		items = recs
	} else {
		recs, err := h.repo.TimelineByUserID(ctx, userIDStr)
		if err != nil {
			return nil, err
		}
		items = recs
	}

	out := make([]TimelineEntry, 0, len(items))
	for _, e := range items {
		amt, err := numericToFloat32(e.Amount)
		if err != nil {
			return nil, err
		}

		var vinr *float32
		if e.ValueInInr.Valid {
			v, err := numericToFloat32(e.ValueInInr)
			if err != nil {
				return nil, err
			}
			vinr = &v
		}

		out = append(out, TimelineEntry{
			ID:          e.ID.String(),
			EntryType:   e.EntryType,
			Asset:       e.Asset,
			Amount:      amt,
			ValueInINR:  vinr,
			ReferenceID: e.ReferenceID,
			GroupID:     e.GroupID,
			OccurredAt:  e.OccurredAt.Time,
			CreatedAt:   e.CreatedAt.Time,
		})
	}

	return map[string]any{
		"entries": out,
		"groups":  groupTimeline(out),
	}, nil
}

type booksCategory string

const (
	booksCategoryAsset   booksCategory = "asset"
	booksCategoryCash    booksCategory = "cash"
	booksCategoryExpense booksCategory = "expense"
	booksCategoryIncome  booksCategory = "income"
	booksCategoryTransfer booksCategory = "transfer"
)

type BooksSummaryTotals struct {
	InflowsInINR  float32 `json:"inflows_in_inr"`
	OutflowsInINR float32 `json:"outflows_in_inr"`
	NetInINR      float32 `json:"net_in_inr"`
	Count         int     `json:"count"`
}

type BooksEntry struct {
	ID           string          `json:"id"`
	Category     string          `json:"category"`
	Direction    string          `json:"direction"`
	Asset        string          `json:"asset"`
	Amount       float32         `json:"amount"`
	ValueInINR   *float32        `json:"value_in_inr,omitempty"`
	ReferenceID  string          `json:"reference_id"`
	GroupID      string          `json:"group_id"`
	OccurredAt   time.Time       `json:"occurred_at"`
	CreatedAt    time.Time       `json:"created_at"`
	Description  string          `json:"description,omitempty"`
	StoryCategory string         `json:"story_category,omitempty"`
	Source       string          `json:"source,omitempty"`
	Counterparty string          `json:"counterparty,omitempty"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
	TransactionType string       `json:"transaction_type,omitempty"`
}

type BooksPeriodSummary struct {
	Start      string                       `json:"start"`
	End        string                       `json:"end"`
	Categories map[string]BooksSummaryTotals `json:"categories"`
}

type BooksSummaryCards struct {
	CashInInINR           float32 `json:"cash_in_in_inr"`
	CashOutInINR          float32 `json:"cash_out_in_inr"`
	FeesPaidInINR         float32 `json:"fees_paid_in_inr"`
	RewardIncomeInINR     float32 `json:"reward_income_in_inr"`
	InternalTransfersInINR  float32 `json:"internal_transfers_in_inr"`
	InternalTransfersOutINR float32 `json:"internal_transfers_out_in_inr"`
	NetCashInINR          float32 `json:"net_cash_in_inr"`
	NetRealizedCashInINR  float32 `json:"net_realized_cash_in_inr"`
	RealizedProfitInINR   float32 `json:"realized_profit_in_inr"`
}

type BooksSummaryPolicies struct {
	TransferTreatment string `json:"transfer_treatment"`
	RealizedTreatment string `json:"realized_treatment"`
}

type BooksSummaryResponse struct {
	Currency      string                       `json:"currency"`
	DerivedFrom   string                       `json:"derived_from"`
	SummaryVersion string                      `json:"summary_version"`
	Bucket        string                       `json:"bucket"`
	From          string                       `json:"from,omitempty"`
	To            string                       `json:"to,omitempty"`
	Categories    map[string]BooksSummaryTotals `json:"categories"`
	Periods       []BooksPeriodSummary         `json:"periods"`
	Cards         BooksSummaryCards            `json:"cards"`
	Realized      BooksRealizedSummary         `json:"realized"`
	Policies      BooksSummaryPolicies         `json:"policies"`
}

func parseOptionalRange(ctx *gofr.Context) (*time.Time, *time.Time, error) {
	fromRaw := ctx.Param("from")
	toRaw := ctx.Param("to")
	if fromRaw == "" && toRaw == "" {
		return nil, nil, nil
	}
	if fromRaw == "" || toRaw == "" {
		return nil, nil, gofrhttp.ErrorMissingParam{Params: []string{"from", "to"}}
	}

	from, err := time.Parse(time.RFC3339, fromRaw)
	if err != nil {
		return nil, nil, gofrhttp.ErrorInvalidParam{Params: []string{"from"}}
	}
	to, err := time.Parse(time.RFC3339, toRaw)
	if err != nil {
		return nil, nil, gofrhttp.ErrorInvalidParam{Params: []string{"to"}}
	}
	if !to.After(from) {
		return nil, nil, gofrhttp.ErrorInvalidParam{Params: []string{"range"}}
	}

	from = from.UTC()
	to = to.UTC()
	return &from, &to, nil
}

func (h *LedgerHandler) listEntriesForRange(ctx *gofr.Context, userID string, from *time.Time, to *time.Time) ([]ledgersql.LedgerEntry, error) {
	if from != nil && to != nil {
		return h.repo.TimelineByUserIDAndRange(ctx, userID, *from, *to)
	}
	return h.repo.TimelineByUserID(ctx, userID)
}

func classifyBooksEntry(entry ledgersql.LedgerEntry) booksCategory {
	txType := strings.ToUpper(extractTransactionType(entry.Metadata))
	switch txType {
	case "AIRDROP", "STAKE_REWARD", "MINING_REWARD", "GIFT_RECEIVED":
		return booksCategoryIncome
	case "TRANSFER":
		return booksCategoryTransfer
	}
	if entry.EntryType == "FEE" {
		return booksCategoryExpense
	}
	if strings.EqualFold(entry.Asset, "INR") {
		return booksCategoryCash
	}
	return booksCategoryAsset
}

func booksDirection(entryType string) string {
	switch entryType {
	case "INFLOW":
		return "inflow"
	case "OUTFLOW", "FEE":
		return "outflow"
	default:
		return "neutral"
	}
}

func textValue(v pgtype.Text) string {
	if !v.Valid {
		return ""
	}
	return v.String
}

func extractTransactionType(metadata json.RawMessage) string {
	if len(metadata) == 0 {
		return ""
	}
	var payload map[string]any
	if err := json.Unmarshal(metadata, &payload); err != nil {
		return ""
	}
	raw, _ := payload["transaction_type"].(string)
	return strings.TrimSpace(raw)
}

func buildBooksEntries(items []ledgersql.LedgerEntry, categoryFilter string) ([]BooksEntry, error) {
	filter := strings.TrimSpace(strings.ToLower(categoryFilter))
	out := make([]BooksEntry, 0, len(items))
	for _, e := range items {
		category := string(classifyBooksEntry(e))
		if filter != "" && category != filter {
			continue
		}

		amt, err := numericToFloat32(e.Amount)
		if err != nil {
			return nil, err
		}

		var vinr *float32
		if e.ValueInInr.Valid {
			v, err := numericToFloat32(e.ValueInInr)
			if err != nil {
				return nil, err
			}
			vinr = &v
		}

		var metadata json.RawMessage
		if len(e.Metadata) > 0 {
			metadata = append(json.RawMessage(nil), e.Metadata...)
		}

		out = append(out, BooksEntry{
			ID:            e.ID.String(),
			Category:      category,
			Direction:     booksDirection(e.EntryType),
			Asset:         e.Asset,
			Amount:        amt,
			ValueInINR:    vinr,
			ReferenceID:   e.ReferenceID,
			GroupID:       e.GroupID,
			OccurredAt:    e.OccurredAt.Time,
			CreatedAt:     e.CreatedAt.Time,
			Description:   textValue(e.Description),
			StoryCategory: textValue(e.Category),
			Source:        textValue(e.Source),
			Counterparty:  textValue(e.Counterparty),
			Metadata:      metadata,
			TransactionType: strings.ToUpper(extractTransactionType(metadata)),
		})
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].OccurredAt.After(out[j].OccurredAt)
	})
	return out, nil
}

func buildBooksSummary(entries []BooksEntry) map[string]BooksSummaryTotals {
	summary := map[string]BooksSummaryTotals{
		string(booksCategoryAsset):   {},
		string(booksCategoryCash):    {},
		string(booksCategoryExpense): {},
		string(booksCategoryIncome):  {},
		string(booksCategoryTransfer): {},
	}

	for _, entry := range entries {
		total := summary[entry.Category]
		total.Count++

		value := float32(0)
		if entry.ValueInINR != nil {
			value = *entry.ValueInINR
		}

		switch entry.Direction {
		case "inflow":
			total.InflowsInINR += value
		case "outflow":
			total.OutflowsInINR += value
		}
		total.NetInINR = total.InflowsInINR - total.OutflowsInINR
		summary[entry.Category] = total
	}

	return summary
}

func parseBucketParam(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "month", nil
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "day", "week", "month":
		return strings.ToLower(strings.TrimSpace(raw)), nil
	default:
		return "", gofrhttp.ErrorInvalidParam{Params: []string{"bucket"}}
	}
}

func bucketWindow(ts time.Time, bucket string) (time.Time, time.Time) {
	t := ts.UTC()
	switch bucket {
	case "day":
		start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
		return start, start.Add(24 * time.Hour)
	case "week":
		weekday := int(t.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(weekday - 1))
		return start, start.AddDate(0, 0, 7)
	default:
		start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
		return start, start.AddDate(0, 1, 0)
	}
}

func buildBooksPeriods(entries []BooksEntry, bucket string) []BooksPeriodSummary {
	type aggregate struct {
		start      time.Time
		end        time.Time
		categories map[string]BooksSummaryTotals
	}

	periods := make(map[string]*aggregate)
	for _, entry := range entries {
		start, end := bucketWindow(entry.OccurredAt, bucket)
		key := start.Format(time.RFC3339)
		agg, ok := periods[key]
		if !ok {
			agg = &aggregate{
				start: start,
				end:   end,
				categories: map[string]BooksSummaryTotals{
					string(booksCategoryAsset):   {},
					string(booksCategoryCash):    {},
					string(booksCategoryExpense): {},
					string(booksCategoryIncome):  {},
					string(booksCategoryTransfer): {},
				},
			}
			periods[key] = agg
		}

		total := agg.categories[entry.Category]
		total.Count++
		value := float32(0)
		if entry.ValueInINR != nil {
			value = *entry.ValueInINR
		}
		switch entry.Direction {
		case "inflow":
			total.InflowsInINR += value
		case "outflow":
			total.OutflowsInINR += value
		}
		total.NetInINR = total.InflowsInINR - total.OutflowsInINR
		agg.categories[entry.Category] = total
	}

	out := make([]BooksPeriodSummary, 0, len(periods))
	for _, agg := range periods {
		out = append(out, BooksPeriodSummary{
			Start:      agg.start.Format(time.RFC3339),
			End:        agg.end.Format(time.RFC3339),
			Categories: agg.categories,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Start > out[j].Start
	})
	return out
}

type BooksRealizedSummary struct {
	Kind                 string  `json:"kind"`
	BuySpendInINR        float32 `json:"buy_spend_in_inr"`
	SellProceedsInINR    float32 `json:"sell_proceeds_in_inr"`
	SpendProceedsInINR   float32 `json:"spend_proceeds_in_inr"`
	RewardIncomeInINR    float32 `json:"reward_income_in_inr"`
	FeeSpendInINR        float32 `json:"fee_spend_in_inr"`
	NetRealizedCashInINR float32 `json:"net_realized_cash_in_inr"`
}

func buildBooksRealizedSummary(entries []BooksEntry) BooksRealizedSummary {
	out := BooksRealizedSummary{Kind: "cash_proxy"}
	for _, entry := range entries {
		value := float32(0)
		if entry.ValueInINR != nil {
			value = *entry.ValueInINR
		}
		switch {
		case entry.Category == string(booksCategoryCash) && entry.Direction == "outflow" && entry.TransactionType == "BUY":
			out.BuySpendInINR += value
		case entry.Category == string(booksCategoryCash) && entry.Direction == "inflow" && entry.TransactionType == "SELL":
			out.SellProceedsInINR += value
		case entry.Category == string(booksCategoryCash) && entry.Direction == "inflow" && entry.TransactionType == "SPEND":
			out.SpendProceedsInINR += value
		case entry.Category == string(booksCategoryIncome):
			out.RewardIncomeInINR += value
		case entry.Category == string(booksCategoryExpense):
			out.FeeSpendInINR += value
		}
	}
	out.NetRealizedCashInINR = out.SellProceedsInINR + out.SpendProceedsInINR + out.RewardIncomeInINR - out.BuySpendInINR - out.FeeSpendInINR
	return out
}

func buildBooksSummaryCards(summary map[string]BooksSummaryTotals, realized BooksRealizedSummary) BooksSummaryCards {
	cash := summary[string(booksCategoryCash)]
	expense := summary[string(booksCategoryExpense)]
	income := summary[string(booksCategoryIncome)]
	transfer := summary[string(booksCategoryTransfer)]

	// Cash-basis approximation: (SELL + SPEND proceeds) - BUY spend.
	// Fees are surfaced separately in the fee card (not netted out here).
	realizedProfit := realized.SellProceedsInINR + realized.SpendProceedsInINR - realized.BuySpendInINR

	return BooksSummaryCards{
		CashInInINR:             cash.InflowsInINR,
		CashOutInINR:            cash.OutflowsInINR,
		FeesPaidInINR:           expense.OutflowsInINR,
		RewardIncomeInINR:       income.InflowsInINR,
		InternalTransfersInINR:  transfer.InflowsInINR,
		InternalTransfersOutINR: transfer.OutflowsInINR,
		NetCashInINR:            cash.NetInINR,
		NetRealizedCashInINR:    realized.NetRealizedCashInINR,
		RealizedProfitInINR:     realizedProfit,
	}
}

type booksFilters struct {
	asset  string
	source string
}

func parseBooksFilters(ctx *gofr.Context) booksFilters {
	return booksFilters{
		asset:  strings.ToUpper(strings.TrimSpace(ctx.Param("asset"))),
		source: strings.TrimSpace(ctx.Param("source")),
	}
}

func filterBooksEntries(entries []BooksEntry, f booksFilters) []BooksEntry {
	if f.asset == "" && f.source == "" {
		return entries
	}
	out := make([]BooksEntry, 0, len(entries))
	for _, e := range entries {
		if f.asset != "" && !strings.EqualFold(e.Asset, f.asset) {
			continue
		}
		if f.source != "" && !strings.EqualFold(e.Source, f.source) {
			continue
		}
		out = append(out, e)
	}
	return out
}

func (h *LedgerHandler) Cashflow(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	fromRaw := ctx.Param("from")
	toRaw := ctx.Param("to")

	userIDStr := fmt.Sprintf("%d", userID)

	var inflowN, outflowN, feeN pgtype.Numeric
	if fromRaw != "" && toRaw != "" {
		from, err := time.Parse(time.RFC3339, fromRaw)
		if err != nil {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"from"}}
		}
		to, err := time.Parse(time.RFC3339, toRaw)
		if err != nil {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"to"}}
		}
		if !to.After(from) {
			return nil, gofrhttp.ErrorInvalidParam{Params: []string{"range"}}
		}
		row, err := h.repo.CashflowByUserIDAndRange(ctx, userIDStr, from, to)
		if err != nil {
			return nil, err
		}
		inflowN, outflowN, feeN = row.InflowInInr, row.OutflowInInr, row.FeeInInr
	} else {
		row, err := h.repo.CashflowByUserID(ctx, userIDStr)
		if err != nil {
			return nil, err
		}
		inflowN, outflowN, feeN = row.InflowInInr, row.OutflowInInr, row.FeeInInr
	}

	inflow, err := numericToFloat32(inflowN)
	if err != nil {
		return nil, err
	}
	outflow, err := numericToFloat32(outflowN)
	if err != nil {
		return nil, err
	}
	fee, err := numericToFloat32(feeN)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"inflow_in_inr":  inflow,
		"outflow_in_inr": outflow,
		"fee_in_inr":     fee,
		"net_in_inr":     inflow - outflow - fee,
	}, nil
}

func (h *LedgerHandler) DailySummary(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	dayRaw := ctx.Param("day")
	if dayRaw == "" {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"day"}}
	}

	day, err := time.Parse("2006-01-02", dayRaw)
	if err != nil {
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"day"}}
	}

	row, err := h.repo.DailySummaryByUserID(ctx, fmt.Sprintf("%d", userID), day)
	if err != nil {
		return nil, err
	}

	inflow, err := numericToFloat32(row.InflowInInr)
	if err != nil {
		return nil, err
	}
	outflow, err := numericToFloat32(row.OutflowInInr)
	if err != nil {
		return nil, err
	}
	fee, err := numericToFloat32(row.FeeInInr)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"day":            dayRaw,
		"inflow_in_inr":  inflow,
		"outflow_in_inr": outflow,
		"fee_in_inr":     fee,
		"net_in_inr":     inflow - outflow - fee,
	}, nil
}

func (h *LedgerHandler) BooksSummary(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	from, to, err := parseOptionalRange(ctx)
	if err != nil {
		return nil, err
	}
	bucket, err := parseBucketParam(ctx.Param("bucket"))
	if err != nil {
		return nil, err
	}
	filters := parseBooksFilters(ctx)

	userIDStr := fmt.Sprintf("%d", userID)

	fromKey := ""
	toKey := ""
	if from != nil && to != nil {
		fromKey = from.Format(time.RFC3339)
		toKey = to.Format(time.RFC3339)
	}
	if h.books != nil {
		if cached, ok := h.books.Get(ctx, userIDStr, bucket, fromKey, toKey, filters.asset, filters.source); ok {
			return *cached, nil
		}
	}

	items, err := h.listEntriesForRange(ctx, userIDStr, from, to)
	if err != nil {
		return nil, err
	}

	entries, err := buildBooksEntries(items, "")
	if err != nil {
		return nil, err
	}
	entries = filterBooksEntries(entries, filters)
	summary := buildBooksSummary(entries)
	realized := buildBooksRealizedSummary(entries)

	resp := BooksSummaryResponse{
		Currency:       "INR",
		DerivedFrom:    "ledger",
		SummaryVersion: "v1",
		Bucket:         bucket,
		Categories:     summary,
		Periods:        buildBooksPeriods(entries, bucket),
		Cards:          buildBooksSummaryCards(summary, realized),
		Realized:       realized,
		Policies: BooksSummaryPolicies{
			TransferTreatment: "internal_transfers_are_bucketed_separately_and_excluded_from_cash_income_expense_cards",
			RealizedTreatment: "books_realized_is_a_cash_proxy_not_tax_profit",
		},
	}
	if from != nil && to != nil {
		resp.From = from.Format(time.RFC3339)
		resp.To = to.Format(time.RFC3339)
	}

	payload := map[string]any{}
	b, err := json.Marshal(resp)
	if err == nil {
		_ = json.Unmarshal(b, &payload)
		if h.books != nil {
			h.books.Set(ctx, userIDStr, bucket, fromKey, toKey, filters.asset, filters.source, payload)
		}
	}

	return resp, nil
}

func (h *LedgerHandler) BooksEntries(ctx *gofr.Context) (interface{}, error) {
	userID, err := h.requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	from, to, err := parseOptionalRange(ctx)
	if err != nil {
		return nil, err
	}

	category := strings.TrimSpace(strings.ToLower(ctx.Param("category")))
	switch category {
	case "", string(booksCategoryAsset), string(booksCategoryCash), string(booksCategoryExpense), string(booksCategoryIncome), string(booksCategoryTransfer):
	default:
		return nil, gofrhttp.ErrorInvalidParam{Params: []string{"category"}}
	}
	filters := parseBooksFilters(ctx)

	userIDStr := fmt.Sprintf("%d", userID)
	items, err := h.listEntriesForRange(ctx, userIDStr, from, to)
	if err != nil {
		return nil, err
	}

	entries, err := buildBooksEntries(items, category)
	if err != nil {
		return nil, err
	}
	entries = filterBooksEntries(entries, filters)

	resp := map[string]any{
		"derived_from": "ledger",
		"items":        entries,
		"count":        len(entries),
		"drilldown_metadata": map[string]any{
			"fields": []string{
				"reference_id",
				"group_id",
				"description",
				"story_category",
				"source",
				"counterparty",
				"metadata",
			},
		},
	}
	if category != "" {
		resp["category"] = category
	}
	if filters.asset != "" {
		resp["asset"] = filters.asset
	}
	if filters.source != "" {
		resp["source"] = filters.source
	}
	if from != nil && to != nil {
		resp["from"] = from.Format(time.RFC3339)
		resp["to"] = to.Format(time.RFC3339)
	}
	return resp, nil
}

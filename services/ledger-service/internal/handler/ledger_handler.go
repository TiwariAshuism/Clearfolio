package handler

import (
	"errors"
	"fmt"
	"sort"
	"time"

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
	repo *repository.LedgerRepository
}

func NewLedgerHandler(repo *repository.LedgerRepository) *LedgerHandler {
	return &LedgerHandler{repo: repo}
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

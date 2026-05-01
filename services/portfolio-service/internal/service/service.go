package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"math/big"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/cache"
	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/calculator"
	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/repository"
	"github.com/jackc/pgx/v5"
)

type PriceProvider interface {
	PriceINR(asset string) (float64, bool)
	AllPrices() map[string]float64
}

type StaticPriceProvider struct {
	m map[string]float64
}

func NewStaticPriceProvider(jsonRates string) (*StaticPriceProvider, error) {
	if jsonRates == "" {
		return &StaticPriceProvider{m: map[string]float64{}}, nil
	}
	var m map[string]float64
	if err := json.Unmarshal([]byte(jsonRates), &m); err != nil {
		return nil, err
	}
	return &StaticPriceProvider{m: m}, nil
}

func (p *StaticPriceProvider) PriceINR(asset string) (float64, bool) {
	if p == nil {
		return 0, false
	}
	v, ok := p.m[asset]
	return v, ok
}

func (p *StaticPriceProvider) AllPrices() map[string]float64 {
	if p == nil {
		return map[string]float64{}
	}
	out := make(map[string]float64, len(p.m))
	for k, v := range p.m {
		out[k] = v
	}
	return out
}

type Service struct {
	repo      *repository.Repository
	cache     *cache.PortfolioCache
	prices    PriceProvider
	snapEvery time.Duration
	log       *slog.Logger
}

func New(repo *repository.Repository, cache *cache.PortfolioCache, prices PriceProvider, snapEvery time.Duration, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	if snapEvery <= 0 {
		snapEvery = 5 * time.Minute
	}
	return &Service{repo: repo, cache: cache, prices: prices, snapEvery: snapEvery, log: log}
}

func (s *Service) ApplyBuy(ctx context.Context, tx pgx.Tx, userID string, asset string, qty *big.Rat, costPaise int64) error {
	if s == nil || s.repo == nil {
		return nil
	}
	if asset == "" || userID == "" {
		return errors.New("missing user_id/asset")
	}

	cur, err := s.repo.GetHoldingForUpdate(ctx, tx, userID, asset)
	if err != nil {
		return err
	}

	state, err := repository.HoldingToState(cur)
	if err != nil {
		return err
	}

	state, err = calculator.ApplyBuy(state, qty, costPaise)
	if err != nil {
		return err
	}

	qtyText := "0"
	if state.Qty != nil {
		qtyText = state.Qty.FloatString(18)
	}
	if state.Qty == nil || state.Qty.Sign() == 0 {
		_ = s.repo.DeleteHolding(ctx, tx, userID, asset)
		return nil
	}

	avg := calculator.AvgCostPaisePerUnit(state)
	if err := s.repo.UpsertHolding(ctx, tx, userID, asset, qtyText, state.TotalCostPaise, avg); err != nil {
		return err
	}

	if s.cache != nil {
		s.cache.Invalidate(ctx, userID)
	}
	return nil
}

func (s *Service) ApplySell(ctx context.Context, tx pgx.Tx, userID string, asset string, qty *big.Rat) error {
	if s == nil || s.repo == nil {
		return nil
	}
	if asset == "" || userID == "" {
		return errors.New("missing user_id/asset")
	}

	cur, err := s.repo.GetHoldingForUpdate(ctx, tx, userID, asset)
	if err != nil {
		return err
	}
	state, err := repository.HoldingToState(cur)
	if err != nil {
		return err
	}

	state, err = calculator.ApplySell(state, qty)
	if err != nil {
		return err
	}

	if state.Qty == nil || state.Qty.Sign() == 0 {
		_ = s.repo.DeleteHolding(ctx, tx, userID, asset)
		if s.cache != nil {
			s.cache.Invalidate(ctx, userID)
		}
		return nil
	}

	qtyText := state.Qty.FloatString(18)
	avg := calculator.AvgCostPaisePerUnit(state)
	if err := s.repo.UpsertHolding(ctx, tx, userID, asset, qtyText, state.TotalCostPaise, avg); err != nil {
		return err
	}

	if s.cache != nil {
		s.cache.Invalidate(ctx, userID)
	}
	return nil
}

func (s *Service) GetPortfolio(ctx context.Context, userID string) (*model.PortfolioSummary, error) {
	if s.cache != nil {
		if v, ok := s.cache.Get(ctx, userID); ok {
			s.maybeRecordSnapshot(ctx, userID, v)
			return v, nil
		}
	}

	holdings, err := s.repo.ListHoldings(ctx, userID)
	if err != nil {
		return nil, err
	}

	asOf := time.Now().UTC()
	prices := map[string]float64{}
	if s.prices != nil {
		prices = s.prices.AllPrices()
	}

	var assets []model.AssetView
	var totalValue float64
	var totalInvested float64

	for _, h := range holdings {
		qtyRat, err := repository.ParseNumericToRat(h.QuantityText)
		if err != nil {
			continue
		}
		qtyF, _ := qtyRat.Float64()
		if qtyF == 0 {
			continue
		}

		avgCostPerUnitPaise := 0.0
		if qtyF > 0 {
			avgCostPerUnitPaise = float64(h.TotalCostPaise) / qtyF
		}
		avgCostInr := avgCostPerUnitPaise / 100.0

		curPrice, ok := prices[h.Asset]
		if !ok {
			curPrice = 0
		}

		value := qtyF * curPrice
		invested := float64(h.TotalCostPaise) / 100.0
		pnl := value - invested
		pnlPct := 0.0
		if invested > 0 {
			pnlPct = (pnl / invested) * 100.0
		}

		totalValue += value
		totalInvested += invested

		assets = append(assets, model.AssetView{
			Asset:            h.Asset,
			Quantity:         qtyF,
			AvgBuyPrice:      avgCostInr,
			CurrentPrice:     curPrice,
			Value:            value,
			UnrealizedPNL:    pnl,
			UnrealizedPNLPct: pnlPct,
		})
	}

	out := &model.PortfolioSummary{
		TotalValueINR:    totalValue,
		TotalInvestedINR: totalInvested,
		TotalPNLINR:      totalValue - totalInvested,
		Assets:           assets,
		AsOf:             asOf,
	}

	if s.cache != nil {
		s.cache.Set(ctx, userID, out)
	}

	s.maybeRecordSnapshot(ctx, userID, out)

	return out, nil
}

// maybeRecordSnapshot appends a row to portfolio_snapshots when SNAPSHOT_INTERVAL
// has elapsed since the last row. History charts read this table; without inserts
// the GET /portfolio/history series stays empty.
func (s *Service) maybeRecordSnapshot(ctx context.Context, userID string, out *model.PortfolioSummary) {
	if s.repo == nil || s.snapEvery <= 0 || out == nil || userID == "" {
		return
	}
	last, ok, err := s.repo.LatestSnapshotCreatedAt(ctx, userID)
	if err != nil {
		s.log.Debug("portfolio snapshot skipped (latest lookup)", "err", err)
		return
	}
	if ok && time.Since(last) < s.snapEvery {
		return
	}

	tvp := int64(math.Round(out.TotalValueINR * 100))
	tip := int64(math.Round(out.TotalInvestedINR * 100))
	tpp := int64(math.Round(out.TotalPNLINR * 100))
	prices := map[string]float64{}
	if s.prices != nil {
		prices = s.prices.AllPrices()
	}

	if err := s.repo.InsertSnapshotCommitted(ctx, userID, tvp, tip, tpp, prices); err != nil {
		s.log.Warn("portfolio snapshot insert failed", "user_id", userID, "err", err)
	}
}

package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/cache"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/engine"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/rules"
	"github.com/jackc/pgx/v5"
)

type Service struct {
	repo  *repository.Repository
	eng   *engine.Engine
	cache *cache.InsightsCache
	log   *slog.Logger
}

func New(repo *repository.Repository, eng *engine.Engine, cache *cache.InsightsCache, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{repo: repo, eng: eng, cache: cache, log: log}
}

func (s *Service) OnUserChanged(ctx context.Context, userID string) error {
	if s == nil || s.repo == nil || s.eng == nil {
		return nil
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	input, err := s.loadInput(ctx, tx, userID)
	if err != nil {
		return err
	}

	if _, err := s.eng.RunForUser(ctx, tx, input); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	if s.cache != nil {
		s.cache.InvalidateUser(ctx, userID)
	}

	return nil
}

func (s *Service) loadInput(ctx context.Context, tx pgx.Tx, userID string) (rules.InputData, error) {
	fees, err := s.repo.WeeklyFees(ctx, tx, userID)
	if err != nil {
		return rules.InputData{}, err
	}

	tradesToday, err := s.repo.TradesToday(ctx, tx, userID)
	if err != nil {
		return rules.InputData{}, err
	}

	ratio, total7d, err := s.repo.NightTradesRatioLast7Days(ctx, tx, userID)
	if err != nil {
		return rules.InputData{}, err
	}

	taxToday, err := s.repo.TaxTodayPaise(ctx, tx, userID)
	if err != nil {
		return rules.InputData{}, err
	}

	taxMonth, err := s.repo.TaxThisMonthPaise(ctx, tx, userID)
	if err != nil {
		return rules.InputData{}, err
	}

	firstTradeAt, err := s.repo.FirstTradeAt(ctx, tx, userID)
	if err != nil {
		return rules.InputData{}, err
	}

	firstPresent := false
	if firstTradeAt != nil {
		now := time.Now().UTC()
		if firstTradeAt.Year() == now.Year() &&
			firstTradeAt.Month() == now.Month() &&
			firstTradeAt.Day() == now.Day() {
			firstPresent = true
		}
	}

	return rules.InputData{
		UserID:              userID,
		WeeklyFeesPaise:     fees,
		TradesToday:         tradesToday,
		NightTradeRatio7d:   ratio,
		TotalTrades7d:       total7d,
		TaxTodayPaise:       taxToday,
		TaxThisMonthPaise:   taxMonth,
		FirstTradeAtPresent: firstPresent,
	}, nil
}

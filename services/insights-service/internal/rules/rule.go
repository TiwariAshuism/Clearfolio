package rules

import (
	"context"

	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/model"
)

type InputData struct {
	UserID string

	WeeklyFeesPaise     int64
	TradesToday         int64
	NightTradeRatio7d   float64
	TotalTrades7d       int64
	TaxTodayPaise       int64
	TaxThisMonthPaise   int64
	FirstTradeAtPresent bool
}

type RuleResult struct {
	Insight  *model.Insight
	RuleKey  string
	DedupKey string

	MinIntervalHours int
	MaxPerDay        int
}

type Rule interface {
	Evaluate(ctx context.Context, in InputData) (*RuleResult, error)
}

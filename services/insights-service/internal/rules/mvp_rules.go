package rules

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/model"
	"github.com/google/uuid"
)

type HighFeesRule struct {
	ThresholdPaise int64
}

func (r HighFeesRule) Evaluate(ctx context.Context, in InputData) (*RuleResult, error) {
	_ = ctx
	if in.WeeklyFeesPaise <= 0 {
		return nil, nil
	}
	th := r.ThresholdPaise
	if th <= 0 {
		th = 5000 * 100
	}
	if in.WeeklyFeesPaise < th {
		return nil, nil
	}

	feesINR := float64(in.WeeklyFeesPaise) / 100.0
	desc := fmt.Sprintf("You spent ₹%.0f in fees this week—more than most traders.", feesINR)

	meta, _ := json.Marshal(map[string]any{
		"weekly_fees_paise": in.WeeklyFeesPaise,
		"threshold_paise":   th,
	})

	return &RuleResult{
		RuleKey:          "high_fees",
		DedupKey:         fmt.Sprintf("high_fees:%s:%s", in.UserID, time.Now().UTC().Format("2006-01-02")),
		MinIntervalHours: 24,
		MaxPerDay:        1,
		Insight: &model.Insight{
			ID:          uuid.Nil,
			UserID:      in.UserID,
			Type:        "fee_alert",
			Title:       "High fees this week",
			Description: desc,
			Severity:    model.SeverityMedium,
			Metadata:    meta,
		},
	}, nil
}

type OvertradingRule struct {
	ThresholdTrades int64
}

func (r OvertradingRule) Evaluate(ctx context.Context, in InputData) (*RuleResult, error) {
	_ = ctx
	th := r.ThresholdTrades
	if th <= 0 {
		th = 10
	}
	if in.TradesToday < th {
		return nil, nil
	}

	meta, _ := json.Marshal(map[string]any{
		"trades_today": in.TradesToday,
		"threshold":    th,
	})

	desc := fmt.Sprintf("You made %d trades today—high activity can reduce profits.", in.TradesToday)

	return &RuleResult{
		RuleKey:          "overtrading",
		DedupKey:         fmt.Sprintf("overtrading:%s:%s", in.UserID, time.Now().UTC().Format("2006-01-02")),
		MinIntervalHours: 24,
		MaxPerDay:        1,
		Insight: &model.Insight{
			UserID:      in.UserID,
			Type:        "behavior_alert",
			Title:       "Overtrading today",
			Description: desc,
			Severity:    model.SeverityMedium,
			Metadata:    meta,
		},
	}, nil
}

type NightTradingRule struct {
	MinTrades7d int64
	Threshold   float64
}

func (r NightTradingRule) Evaluate(ctx context.Context, in InputData) (*RuleResult, error) {
	_ = ctx
	minTrades := r.MinTrades7d
	if minTrades <= 0 {
		minTrades = 10
	}
	if in.TotalTrades7d < minTrades {
		return nil, nil
	}
	th := r.Threshold
	if th <= 0 {
		th = 0.60
	}
	if in.NightTradeRatio7d < th {
		return nil, nil
	}

	meta, _ := json.Marshal(map[string]any{
		"night_trade_ratio_7d": in.NightTradeRatio7d,
		"total_trades_7d":      in.TotalTrades7d,
		"threshold":            th,
	})

	desc := "You mostly trade at night—this often leads to impulsive decisions."

	return &RuleResult{
		RuleKey:          "night_trading",
		DedupKey:         fmt.Sprintf("night_trading:%s:%s", in.UserID, time.Now().UTC().Format("2006-01-02")),
		MinIntervalHours: 24,
		MaxPerDay:        1,
		Insight: &model.Insight{
			UserID:      in.UserID,
			Type:        "behavior_alert",
			Title:       "Night trading pattern",
			Description: desc,
			Severity:    model.SeverityLow,
			Metadata:    meta,
		},
	}, nil
}

type TaxSpikeTodayRule struct {
	ThresholdPaise int64
}

func (r TaxSpikeTodayRule) Evaluate(ctx context.Context, in InputData) (*RuleResult, error) {
	_ = ctx
	th := r.ThresholdPaise
	if th <= 0 {
		th = 5000 * 100
	}
	if in.TaxTodayPaise < th {
		return nil, nil
	}

	taxINR := float64(in.TaxTodayPaise) / 100.0
	desc := fmt.Sprintf("You triggered ₹%.0f in tax today from recent trades.", taxINR)

	meta, _ := json.Marshal(map[string]any{
		"tax_today_paise": in.TaxTodayPaise,
		"threshold_paise": th,
	})

	return &RuleResult{
		RuleKey:          "tax_spike_today",
		DedupKey:         fmt.Sprintf("tax_spike_today:%s:%s", in.UserID, time.Now().UTC().Format("2006-01-02")),
		MinIntervalHours: 24,
		MaxPerDay:        1,
		Insight: &model.Insight{
			UserID:      in.UserID,
			Type:        "tax_alert",
			Title:       "Tax spike today",
			Description: desc,
			Severity:    model.SeverityHigh,
			Metadata:    meta,
		},
	}, nil
}

type FirstTradeRule struct{}

func (r FirstTradeRule) Evaluate(ctx context.Context, in InputData) (*RuleResult, error) {
	_ = ctx
	if !in.FirstTradeAtPresent {
		return nil, nil
	}

	meta, _ := json.Marshal(map[string]any{
		"event": "first_trade",
	})

	return &RuleResult{
		RuleKey:          "first_trade",
		DedupKey:         fmt.Sprintf("first_trade:%s", in.UserID),
		MinIntervalHours: 24 * 365,
		MaxPerDay:        1,
		Insight: &model.Insight{
			UserID:      in.UserID,
			Type:        "engagement",
			Title:       "First trade",
			Description: "Nice—your first trade is in. Want to see how it impacts tax?",
			Severity:    model.SeverityLow,
			Metadata:    meta,
		},
	}, nil
}

func DefaultRules() []Rule {
	return []Rule{
		HighFeesRule{},
		TaxSpikeTodayRule{},
		OvertradingRule{},
		NightTradingRule{},
		FirstTradeRule{},
	}
}

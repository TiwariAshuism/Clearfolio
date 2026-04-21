package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/repository"
	"github.com/jackc/pgx/v5"
)

type DecisionEngine struct {
	repo *repository.Repository
}

func NewDecisionEngine(repo *repository.Repository) *DecisionEngine {
	return &DecisionEngine{repo: repo}
}

func (e *DecisionEngine) ShouldNotify(ctx context.Context, tx pgx.Tx, insight *model.Insight) (bool, string, error) {
	// 1. Eligibility Check
	if !e.isEligible(insight) {
		return false, "not_eligible", nil
	}

	// 2. Dedup Check
	if insight.DedupKey != "" {
		exists, err := e.repo.DedupExists(ctx, tx, insight.DedupKey, 24*time.Hour)
		if err != nil {
			return false, "", err
		}
		if exists {
			return false, "deduped", nil
		}
	}

	// 3. Frequency Control
	dailyCount, err := e.repo.CountNotificationsToday(ctx, tx, insight.UserID)
	if err != nil {
		return false, "", err
	}
	if dailyCount >= 3 {
		return false, "daily_limit_reached", nil
	}

	weeklyCount, err := e.repo.CountNotificationsWeekly(ctx, tx, insight.UserID)
	if err != nil {
		return false, "", err
	}
	if weeklyCount >= 10 {
		return false, "weekly_limit_reached", nil
	}

	return true, "", nil
}

func (e *DecisionEngine) isEligible(insight *model.Insight) bool {
	// High severity insights are always eligible
	if insight.Severity == model.SeverityHigh {
		return true
	}

	// For MVP, we only notify high severity or specific types
	switch insight.Type {
	case "tax_spike", "large_loss":
		return true
	default:
		return false
	}
}

func (e *DecisionEngine) GenerateDedupKey(userID, insightType string) string {
	return fmt.Sprintf("%s:%s:%s", userID, insightType, time.Now().Truncate(24*time.Hour).Format("2006-01-02"))
}

// SendAt determines when an eligible insight should be delivered.
// MVP timing strategy:
// - Immediate for high-severity + tax spikes + large loss.
// - 7 PM UTC same-day for fee_alert / overtrading / low urgency.
func (e *DecisionEngine) SendAt(insight *model.Insight) time.Time {
	now := time.Now().UTC()
	if insight.Severity == model.SeverityHigh {
		return now
	}
	switch insight.Type {
	case "tax_spike", "large_loss":
		return now
	default:
		// Batch at 7 PM UTC.
		batch := time.Date(now.Year(), now.Month(), now.Day(), 19, 0, 0, 0, time.UTC)
		if batch.Before(now) {
			batch = batch.Add(24 * time.Hour)
		}
		return batch
	}
}

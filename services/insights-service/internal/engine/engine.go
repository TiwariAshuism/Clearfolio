package engine

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/rules"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Config struct {
	Cooldown    time.Duration
	MaxPerDay   int
	RuleTimeout time.Duration
}

type Engine struct {
	repo  *repository.Repository
	rules []rules.Rule
	cfg   Config
	log   *slog.Logger
}

func New(repo *repository.Repository, ruleSet []rules.Rule, cfg Config, log *slog.Logger) *Engine {
	if cfg.Cooldown <= 0 {
		cfg.Cooldown = 24 * time.Hour
	}
	if cfg.MaxPerDay <= 0 {
		cfg.MaxPerDay = 3
	}
	if cfg.RuleTimeout <= 0 {
		cfg.RuleTimeout = 2 * time.Second
	}
	if log == nil {
		log = slog.Default()
	}
	if len(ruleSet) == 0 {
		ruleSet = rules.DefaultRules()
	}
	return &Engine{repo: repo, rules: ruleSet, cfg: cfg, log: log}
}

type RunResult struct {
	Generated []model.Insight
}

func (e *Engine) RunForUser(ctx context.Context, tx pgx.Tx, in rules.InputData) (RunResult, error) {
	if e == nil || e.repo == nil {
		return RunResult{}, nil
	}

	countToday, err := e.repo.CountInsightsToday(ctx, tx, in.UserID)
	if err != nil {
		return RunResult{}, err
	}
	if countToday >= e.cfg.MaxPerDay {
		return RunResult{}, nil
	}

	type candidate struct {
		rules.RuleResult
	}

	var cands []candidate
	for _, r := range e.rules {
		rctx, cancel := context.WithTimeout(ctx, e.cfg.RuleTimeout)
		res, rerr := r.Evaluate(rctx, in)
		cancel()
		if rerr != nil {
			e.log.Warn("rule evaluate failed", "err", rerr)
			continue
		}
		if res == nil || res.Insight == nil {
			continue
		}
		if res.RuleKey == "" || res.DedupKey == "" {
			e.log.Warn("rule returned missing rule_key/dedup_key", "rule_key", res.RuleKey)
			continue
		}
		cands = append(cands, candidate{RuleResult: *res})
	}

	if len(cands) == 0 {
		return RunResult{}, nil
	}

	sort.SliceStable(cands, func(i, j int) bool {
		return severityRank(cands[i].Insight.Severity) > severityRank(cands[j].Insight.Severity)
	})

	remaining := e.cfg.MaxPerDay - countToday
	if remaining <= 0 {
		return RunResult{}, nil
	}
	if remaining > 3 {
		remaining = 3
	}

	var out []model.Insight
	for _, cand := range cands {
		if len(out) >= remaining {
			break
		}

		exists, err := e.repo.DedupExistsWithin(ctx, tx, in.UserID, cand.DedupKey, e.cfg.Cooldown)
		if err != nil {
			return RunResult{}, err
		}
		if exists {
			continue
		}

		allowed, err := e.repo.TryRuleRateLimit(
			ctx,
			tx,
			in.UserID,
			cand.RuleKey,
			time.Duration(cand.MinIntervalHours)*time.Hour,
			cand.MaxPerDay,
		)
		if err != nil {
			return RunResult{}, err
		}
		if !allowed {
			continue
		}

		now := time.Now().UTC()
		id, err := e.repo.InsertInsight(ctx, tx, repository.InsightInsert{
			UserID:      in.UserID,
			Type:        cand.Insight.Type,
			Title:       cand.Insight.Title,
			Description: cand.Insight.Description,
			Severity:    cand.Insight.Severity,
			Metadata:    cand.Insight.Metadata,
			CreatedAt:   now,
			ExpiresAt:   cand.Insight.ExpiresAt,
			DedupKey:    cand.DedupKey,
		})
		if err != nil {
			return RunResult{}, err
		}

		cand.Insight.ID = id
		cand.Insight.CreatedAt = now
		cand.Insight.DedupKey = cand.DedupKey
		out = append(out, *cand.Insight)
	}

	return RunResult{Generated: out}, nil
}

func severityRank(s model.Severity) int {
	switch s {
	case model.SeverityHigh:
		return 3
	case model.SeverityMedium:
		return 2
	default:
		return 1
	}
}

func ParseUserID(u uint64) string {
	return fmt.Sprintf("%d", u)
}

func ParseInsightID(raw string) (uuid.UUID, error) {
	return uuid.Parse(raw)
}

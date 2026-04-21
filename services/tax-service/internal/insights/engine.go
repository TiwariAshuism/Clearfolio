package insights

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
	"github.com/jackc/pgx/v5"
)

type EngineConfig struct {
	MinInterval time.Duration
	MaxPerDay   int
}

type Engine struct {
	repo *repository.TaxRepository
	cfg  EngineConfig
}

func NewEngine(repo *repository.TaxRepository, cfg EngineConfig) *Engine {
	if cfg.MinInterval <= 0 {
		cfg.MinInterval = 5 * time.Minute
	}
	if cfg.MaxPerDay <= 0 {
		cfg.MaxPerDay = 10
	}
	return &Engine{repo: repo, cfg: cfg}
}

type SellInsight struct {
	Type       string `json:"type"`
	SellID     string `json:"sell_id"`
	ProfitPaise int64 `json:"profit_paise"`
	TaxPaise    int64 `json:"tax_paise"`
	TDSPaise    int64 `json:"tds_paise"`
	CreatedAt  string `json:"created_at"`
}

// OnSell stores a deduped insight for a SELL-triggered tax change.
func (e *Engine) OnSell(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
	sellID string,
	profitPaise int64,
	taxPaise int64,
	tdsPaise int64,
) error {
	if e == nil || e.repo == nil {
		return nil
	}

	allowed, err := e.repo.InsightTryRateLimit(
		ctx, tx, userID, "SELL_TAX_TRIGGERED", e.cfg.MinInterval, e.cfg.MaxPerDay,
	)
	if err != nil {
		return err
	}
	if !allowed {
		return nil
	}

	key := fmt.Sprintf("sell-tax:%s", sellID)

	payload, err := json.Marshal(SellInsight{
		Type:        "SELL_TAX_TRIGGERED",
		SellID:      sellID,
		ProfitPaise: profitPaise,
		TaxPaise:    taxPaise,
		TDSPaise:    tdsPaise,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339Nano),
	})
	if err != nil {
		return err
	}

	_, err = e.repo.InsertInsightDeduped(ctx, tx, userID, key, payload)
	return err
}


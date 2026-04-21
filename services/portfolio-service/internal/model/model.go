package model

import (
	"time"

	"github.com/google/uuid"
)

type Holding struct {
	ID                uuid.UUID `json:"id"`
	UserID            string    `json:"user_id"`
	Asset             string    `json:"asset"`
	QuantityText      string    `json:"quantity"`
	TotalCostPaise    int64     `json:"total_cost_basis_paise"`
	AvgCostPerUnitINR float64   `json:"avg_buy_price_inr"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type AssetView struct {
	Asset            string  `json:"asset"`
	Quantity         float64 `json:"quantity"`
	AvgBuyPrice      float64 `json:"avg_price_inr"`
	CurrentPrice     float64 `json:"current_price_inr"`
	Value            float64 `json:"value_inr"`
	UnrealizedPNL    float64 `json:"unrealized_pnl_inr"`
	UnrealizedPNLPct float64 `json:"unrealized_pnl_pct"`
}

type PortfolioSummary struct {
	TotalValueINR    float64     `json:"total_value_inr"`
	TotalInvestedINR float64     `json:"total_invested_inr"`
	TotalPNLINR      float64     `json:"total_pnl_inr"`
	Assets           []AssetView `json:"assets"`
	AsOf             time.Time   `json:"as_of"`
}

type HistoryPoint struct {
	Timestamp        time.Time `json:"timestamp"`
	TotalValueINR    float64   `json:"total_value_inr"`
	TotalInvestedINR float64   `json:"total_invested_inr"`
	TotalPNLINR      float64   `json:"total_pnl_inr"`
}

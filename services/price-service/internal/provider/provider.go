package provider

import (
	"context"
	"time"
)

type Price struct {
	Asset     string
	Price     float64
	Currency  string
	Timestamp time.Time
	Source    string
}

type Provider interface {
	Name() string
	GetPrice(ctx context.Context, asset string) (Price, error)
}

// BatchProvider is optional. If implemented, the service can fetch multiple assets
// in a single upstream request to reduce provider load and latency.
type BatchProvider interface {
	Name() string
	GetPrices(ctx context.Context, assets []string) (map[string]Price, error)
}


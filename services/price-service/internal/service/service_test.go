package service

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/observability"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/provider"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/provider/coingecko"
	"github.com/prometheus/client_golang/prometheus"
)

type stubCache struct {
	q map[string]model.Quote
}

func (c *stubCache) GetQuote(_ context.Context, asset string) (model.Quote, error) {
	if v, ok := c.q[asset]; ok {
		return v, nil
	}
	return model.Quote{}, errors.New("miss")
}
func (c *stubCache) SetQuote(_ context.Context, q model.Quote, _ time.Duration) error {
	if c.q == nil {
		c.q = map[string]model.Quote{}
	}
	c.q[q.Asset] = q
	return nil
}
func (c *stubCache) GetFX(_ context.Context, _ string) (float64, error) { return 0, errors.New("miss") }
func (c *stubCache) SetFX(_ context.Context, _ string, _ float64, _ time.Duration) error {
	return nil
}

type stubProvider struct {
	name string
	fn   func(ctx context.Context, asset string) (provider.Price, error)
}

func (s stubProvider) Name() string { return s.name }
func (s stubProvider) GetPrice(ctx context.Context, asset string) (provider.Price, error) {
	return s.fn(ctx, asset)
}

type stubBatchProvider struct {
	name string
	fn   func(ctx context.Context, assets []string) (map[string]provider.Price, error)
}

func (s stubBatchProvider) Name() string { return s.name }
func (s stubBatchProvider) GetPrice(ctx context.Context, asset string) (provider.Price, error) {
	return provider.Price{}, errors.New("not implemented")
}
func (s stubBatchProvider) GetPrices(ctx context.Context, assets []string) (map[string]provider.Price, error) {
	return s.fn(ctx, assets)
}

func TestFallback_BinanceFails_CoinGeckoSucceeds(t *testing.T) {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn}))
	reg := prometheus.NewRegistry()
	m := observability.NewMetrics(reg)

	c := &stubCache{q: map[string]model.Quote{}}

	p1 := stubProvider{
		name: "binance",
		fn: func(ctx context.Context, asset string) (provider.Price, error) {
			return provider.Price{}, errors.New("binance down")
		},
	}
	p2 := stubProvider{
		name: "coingecko",
		fn: func(ctx context.Context, asset string) (provider.Price, error) {
			return provider.Price{
				Asset:     asset,
				Price:     100.0,
				Currency:  "INR",
				Timestamp: time.Now().UTC(),
				Source:    "coingecko",
			}, nil
		},
	}

	svc := New((*cacheAdapter)(c), []provider.Provider{p1, p2}, nil, Config{}, log, m, nil)

	q, err := svc.GetPrice(context.Background(), "BTC")
	if err != nil {
		t.Fatalf("expected success, got err: %v", err)
	}
	if q.Currency != "INR" {
		t.Fatalf("expected INR, got %s", q.Currency)
	}
	if q.Price != 100.0 {
		t.Fatalf("unexpected price %v", q.Price)
	}
}

func TestFallback_AllProvidersFail_ReturnsCached(t *testing.T) {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn}))
	reg := prometheus.NewRegistry()
	m := observability.NewMetrics(reg)

	cached := model.Quote{Asset: "BTC", Price: 123, Currency: "INR", Timestamp: time.Now().UTC(), Source: "cache"}
	c := &stubCache{q: map[string]model.Quote{"BTC": cached}}

	p1 := stubProvider{name: "binance", fn: func(ctx context.Context, asset string) (provider.Price, error) {
		return provider.Price{}, errors.New("fail")
	}}
	p2 := stubProvider{name: "coingecko", fn: func(ctx context.Context, asset string) (provider.Price, error) {
		return provider.Price{}, errors.New("fail")
	}}

	svc := New((*cacheAdapter)(c), []provider.Provider{p1, p2}, nil, Config{}, log, m, nil)
	q, err := svc.GetPrice(context.Background(), "BTC")
	if err != nil {
		t.Fatalf("expected cached success, got err: %v", err)
	}
	if q.Price != 123 {
		t.Fatalf("expected cached price, got %v", q.Price)
	}
}

func TestGlitchFilter_DropsSpikeWithinWindow(t *testing.T) {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn}))
	reg := prometheus.NewRegistry()
	m := observability.NewMetrics(reg)

	old := model.Quote{
		Asset:     "BTC",
		Price:     100,
		Currency:  "INR",
		Timestamp: time.Now().UTC(),
		Source:    "cache",
	}
	c := &stubCache{q: map[string]model.Quote{"BTC": old}}

	p := stubProvider{name: "coingecko", fn: func(ctx context.Context, asset string) (provider.Price, error) {
		return provider.Price{
			Asset:     "BTC",
			Price:     200, // +100%
			Currency:  "INR",
			Timestamp: time.Now().UTC(),
			Source:    "coingecko",
		}, nil
	}}

	svc := New((*cacheAdapter)(c), []provider.Provider{p}, &coingecko.Provider{}, Config{
		GlitchMaxPct: 0.20,
		GlitchWindow: 1 * time.Second,
	}, log, m, nil)

	q, err := svc.GetPrice(context.Background(), "BTC")
	if err != nil {
		t.Fatalf("expected cached value returned, got err: %v", err)
	}
	if q.Price != 100 {
		t.Fatalf("expected old price kept, got %v", q.Price)
	}
}

type countingBatchCache struct {
	getQuoteCalls  int
	getQuotesCalls int
}

func (c *countingBatchCache) GetQuote(_ context.Context, _ string) (model.Quote, error) {
	c.getQuoteCalls++
	return model.Quote{}, errors.New("miss")
}
func (c *countingBatchCache) SetQuote(_ context.Context, _ model.Quote, _ time.Duration) error {
	return nil
}
func (c *countingBatchCache) GetFX(_ context.Context, _ string) (float64, error) { return 0, errors.New("miss") }
func (c *countingBatchCache) SetFX(_ context.Context, _ string, _ float64, _ time.Duration) error {
	return nil
}
func (c *countingBatchCache) GetQuotes(_ context.Context, _ []string) (map[string]model.Quote, error) {
	c.getQuotesCalls++
	return map[string]model.Quote{}, nil
}

func TestGetPrices_UsesBatchCache_WhenAvailable(t *testing.T) {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn}))
	reg := prometheus.NewRegistry()
	m := observability.NewMetrics(reg)

	cache := &countingBatchCache{}
	p := stubBatchProvider{
		name: "batch",
		fn: func(ctx context.Context, assets []string) (map[string]provider.Price, error) {
			out := make(map[string]provider.Price, len(assets))
			for _, a := range assets {
				out[a] = provider.Price{
					Asset:     a,
					Price:     100.0,
					Currency:  "INR",
					Timestamp: time.Now().UTC(),
					Source:    "batch",
				}
			}
			return out, nil
		},
	}

	svc := New(cache, []provider.Provider{p}, nil, Config{}, log, m, nil)

	_, err := svc.GetPrices(context.Background(), []string{"BTC", "ETH"})
	if err != nil {
		t.Fatalf("expected success, got err: %v", err)
	}
	if cache.getQuotesCalls != 1 {
		t.Fatalf("expected batch GetQuotes called once, got %d", cache.getQuotesCalls)
	}
	if cache.getQuoteCalls != 0 {
		t.Fatalf("expected per-asset GetQuote not used, got %d", cache.getQuoteCalls)
	}
}

type stubCMC struct {
	id int
}

func (s stubCMC) Name() string { return "coinmarketcap" }

func (s stubCMC) MapSymbolToID(_ context.Context, _ string) (int, error) {
	return s.id, nil
}

func (s stubCMC) QuotesHistorical(
	_ context.Context,
	_ int,
	_ time.Time,
	_ time.Time,
	_ string,
	_ string,
) ([]model.HistoricalPoint, error) {
	return []model.HistoricalPoint{
		{Timestamp: time.Now().UTC(), Price: 1.23, Currency: "INR", Source: "coinmarketcap"},
	}, nil
}

func TestGetHistorical_UsesCMC(t *testing.T) {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn}))
	reg := prometheus.NewRegistry()
	m := observability.NewMetrics(reg)

	svc := New(nil, nil, nil, Config{}, log, m, nil)
	svc.SetCoinMarketCapClient(stubCMC{id: 1}, time.Minute)

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	pts, err := svc.GetHistorical(context.Background(), "BTC", from, to, "daily")
	if err != nil {
		t.Fatalf("expected success, got err: %v", err)
	}
	if len(pts) != 1 {
		t.Fatalf("points=%d want 1", len(pts))
	}
	if pts[0].Currency != "INR" {
		t.Fatalf("currency=%q want INR", pts[0].Currency)
	}
}

// cacheAdapter adapts stubCache to the real cache.PriceCache methods used by Service.
// This avoids pulling redis into unit tests.
type cacheAdapter stubCache

func (c *cacheAdapter) GetQuote(ctx context.Context, asset string) (model.Quote, error) {
	return (*stubCache)(c).GetQuote(ctx, asset)
}
func (c *cacheAdapter) SetQuote(ctx context.Context, q model.Quote, ttl time.Duration) error {
	return (*stubCache)(c).SetQuote(ctx, q, ttl)
}
func (c *cacheAdapter) GetFX(ctx context.Context, pair string) (float64, error) {
	return (*stubCache)(c).GetFX(ctx, pair)
}
func (c *cacheAdapter) SetFX(ctx context.Context, pair string, value float64, ttl time.Duration) error {
	return (*stubCache)(c).SetFX(ctx, pair, value, ttl)
}


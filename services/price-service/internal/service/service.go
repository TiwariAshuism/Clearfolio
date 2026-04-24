package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/observability"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/provider"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/provider/coingecko"
)

var ErrNotFound = errors.New("price not found")

type Config struct {
	PriceTTL      time.Duration
	GlitchMaxPct  float64
	GlitchWindow  time.Duration
	FXCacheTTL    time.Duration
	CacheCurrency string

	EnablePriceUpdatedEvents bool
	PriceUpdatedTopic        string
}

type Cache interface {
	GetQuote(ctx context.Context, asset string) (model.Quote, error)
	SetQuote(ctx context.Context, q model.Quote, ttl time.Duration) error

	GetFX(ctx context.Context, pair string) (float64, error)
	SetFX(ctx context.Context, pair string, value float64, ttl time.Duration) error
}

type BatchCache interface {
	GetQuotes(ctx context.Context, assets []string) (map[string]model.Quote, error)
}

type Service struct {
	cache     Cache
	providers []provider.Provider
	cg        *coingecko.Provider
	cfg       Config
	log       *slog.Logger
	metrics   *observability.Metrics
	publisher events.Publisher

	inflight sync.Map
}

func New(
	cache Cache,
	providers []provider.Provider,
	cg *coingecko.Provider,
	cfg Config,
	log *slog.Logger,
	metrics *observability.Metrics,
	publisher events.Publisher,
) *Service {
	if cfg.CacheCurrency == "" {
		cfg.CacheCurrency = "INR"
	}
	if cfg.PriceUpdatedTopic == "" {
		cfg.PriceUpdatedTopic = "price.updated.v1"
	}
	if cfg.FXCacheTTL <= 0 {
		cfg.FXCacheTTL = 30 * time.Second
	}
	if cfg.PriceTTL <= 0 {
		cfg.PriceTTL = 10 * time.Second
	}
	if cfg.GlitchWindow <= 0 {
		cfg.GlitchWindow = 1 * time.Second
	}
	if cfg.GlitchMaxPct <= 0 {
		cfg.GlitchMaxPct = 0.20
	}

	return &Service{
		cache:     cache,
		providers: providers,
		cg:        cg,
		cfg:       cfg,
		log:       log,
		metrics:   metrics,
		publisher: publisher,
	}
}

func normalizeAsset(asset string) (string, error) {
	a := strings.ToUpper(strings.TrimSpace(asset))
	if a == "" {
		return "", fmt.Errorf("empty asset")
	}
	if strings.ContainsAny(a, " \t\n\r") {
		return "", fmt.Errorf("invalid asset")
	}
	return a, nil
}

func (s *Service) GetPrice(ctx context.Context, asset string) (model.Quote, error) {
	a, err := normalizeAsset(asset)
	if err != nil {
		return model.Quote{}, err
	}

	if s.cache != nil {
		start := time.Now()
		q, err := s.cache.GetQuote(ctx, a)
		if err == nil {
			if s.metrics != nil {
				s.metrics.CacheHits.Inc()
			}
			s.log.Debug(
				"price cache hit",
				"asset", a,
				"cache_hit", true,
				"latency_ms", time.Since(start).Milliseconds(),
			)
			s.refreshAsync(a)
			return q, nil
		}
		if s.metrics != nil {
			s.metrics.CacheMisses.Inc()
		}
		s.log.Debug(
			"price cache miss",
			"asset", a,
			"cache_hit", false,
			"latency_ms", time.Since(start).Milliseconds(),
			"err", err,
		)
	}

	q, err := s.fetchAndMaybeCache(ctx, a, model.Quote{})
	if err != nil {
		if s.cache != nil {
			if cached, cacheErr := s.cache.GetQuote(ctx, a); cacheErr == nil {
				return cached, nil
			}
		}
		return model.Quote{}, ErrNotFound
	}
	return q, nil
}

func (s *Service) GetPrices(ctx context.Context, assets []string) (map[string]model.Quote, error) {
	normalized := make([]string, 0, len(assets))
	for _, raw := range assets {
		a, err := normalizeAsset(raw)
		if err != nil {
			continue
		}
		normalized = append(normalized, a)
	}
	if len(normalized) == 0 {
		return nil, fmt.Errorf("no valid assets")
	}

	out := make(map[string]model.Quote, len(normalized))
	misses := make([]string, 0)

	// 1) Cache-first.
	if s.cache != nil {
		if bc, ok := s.cache.(BatchCache); ok {
			start := time.Now()
			hits, err := bc.GetQuotes(ctx, normalized)
			if err != nil {
				s.log.Debug(
					"batch cache get failed; falling back to per-asset",
					"cache_hit", false,
					"latency_ms", time.Since(start).Milliseconds(),
					"err", err,
				)
			} else {
				s.log.Debug(
					"batch cache get ok",
					"cache_hit", true,
					"latency_ms", time.Since(start).Milliseconds(),
					"requested", len(normalized),
					"hits", len(hits),
				)
				for a, q := range hits {
					out[a] = q
				}
				for _, a := range normalized {
					if _, ok := out[a]; ok {
						if s.metrics != nil {
							s.metrics.CacheHits.Inc()
						}
						continue
					}
					if s.metrics != nil {
						s.metrics.CacheMisses.Inc()
					}
					misses = append(misses, a)
				}
			}
		}

		if len(out) == 0 && len(misses) == 0 {
			// Batch cache unavailable or failed; default to per-asset.
			for _, a := range normalized {
				start := time.Now()
				q, err := s.cache.GetQuote(ctx, a)
				if err == nil {
					if s.metrics != nil {
						s.metrics.CacheHits.Inc()
					}
					s.log.Debug(
						"price cache hit",
						"asset", a,
						"cache_hit", true,
						"latency_ms", time.Since(start).Milliseconds(),
					)
					out[a] = q
					continue
				}
				if s.metrics != nil {
					s.metrics.CacheMisses.Inc()
				}
				s.log.Debug(
					"price cache miss",
					"asset", a,
					"cache_hit", false,
					"latency_ms", time.Since(start).Milliseconds(),
					"err", err,
				)
				misses = append(misses, a)
			}
		}
	} else {
		misses = append(misses, normalized...)
	}

	// Refresh cached values asynchronously.
	for _, a := range normalized {
		if _, ok := out[a]; ok {
			s.refreshAsync(a)
		}
	}

	// 2) Batch fetch for misses, with provider fallback.
	if len(misses) > 0 {
		fetched := s.fetchBatch(ctx, misses)
		for a, q := range fetched {
			out[a] = q
		}
	}

	if len(out) == 0 {
		return nil, ErrNotFound
	}

	return out, nil
}

func (s *Service) refreshAsync(asset string) {
	if _, loaded := s.inflight.LoadOrStore(asset, struct{}{}); loaded {
		return
	}

	go func() {
		defer s.inflight.Delete(asset)

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		var old model.Quote
		if s.cache != nil {
			if cached, err := s.cache.GetQuote(ctx, asset); err == nil {
				old = cached
			}
		}

		if _, err := s.fetchAndMaybeCache(ctx, asset, old); err != nil {
			s.log.Debug("background refresh failed", "asset", asset, "err", err)
		}
	}()
}

func (s *Service) FetchAndCache(ctx context.Context, asset string) error {
	a, err := normalizeAsset(asset)
	if err != nil {
		return err
	}

	var old model.Quote
	if s.cache != nil {
		if cached, err := s.cache.GetQuote(ctx, a); err == nil {
			old = cached
		}
	}
	_, err = s.fetchAndMaybeCache(ctx, a, old)
	return err
}

func (s *Service) fetchAndMaybeCache(ctx context.Context, asset string, old model.Quote) (model.Quote, error) {
	for _, p := range s.providers {
		start := time.Now()
		price, err := p.GetPrice(ctx, asset)
		latency := time.Since(start)
		if s.metrics != nil {
			s.metrics.FetchLatencySec.WithLabelValues(p.Name()).Observe(latency.Seconds())
		}

		if err != nil {
			s.log.Debug(
				"provider price fetch failed",
				"asset", asset,
				"provider", p.Name(),
				"latency_ms", latency.Milliseconds(),
				"err", err,
			)
			if s.metrics != nil {
				s.metrics.ProviderErrors.WithLabelValues(p.Name()).Inc()
			}
			continue
		}
		s.log.Debug(
			"provider price fetch ok",
			"asset", asset,
			"provider", p.Name(),
			"latency_ms", latency.Milliseconds(),
		)

		q, err := s.normalizeToINR(ctx, price)
		if err != nil {
			s.log.Debug(
				"price normalization failed",
				"asset", asset,
				"provider", p.Name(),
				"err", err,
			)
			if s.metrics != nil {
				s.metrics.ProviderErrors.WithLabelValues(p.Name()).Inc()
			}
			continue
		}

		if s.isGlitch(old, q) {
			if s.metrics != nil {
				s.metrics.GlitchDrops.Inc()
			}
			return old, fmt.Errorf("glitch dropped")
		}

		if s.cache != nil {
			if err := s.cache.SetQuote(ctx, q, s.cfg.PriceTTL); err != nil {
				s.log.Warn("cache set failed", "asset", q.Asset, "err", err)
			}
		}

		if s.publisher != nil && s.cfg.EnablePriceUpdatedEvents {
			payload, err := json.Marshal(q)
			if err == nil {
				if pubErr := s.publisher.Publish(ctx, s.cfg.PriceUpdatedTopic, q.Asset, payload); pubErr != nil {
					s.log.Debug(
						"price.updated publish failed",
						"asset", q.Asset,
						"provider", p.Name(),
						"err", pubErr,
					)
				}
			}
		}

		return q, nil
	}

	return model.Quote{}, fmt.Errorf("all providers failed")
}

func (s *Service) fetchBatch(ctx context.Context, assets []string) map[string]model.Quote {
	remaining := make(map[string]model.Quote, len(assets))
	for _, a := range assets {
		remaining[a] = model.Quote{}
	}

	out := make(map[string]model.Quote, 0)

	for _, p := range s.providers {
		if len(remaining) == 0 {
			break
		}

		var batch provider.BatchProvider
		var ok bool
		if batch, ok = p.(provider.BatchProvider); !ok {
			// fall back to single fetch per asset for this provider
			for a := range remaining {
				q, err := s.fetchAndMaybeCache(ctx, a, model.Quote{})
				if err == nil && q.Asset != "" {
					out[a] = q
					delete(remaining, a)
				}
			}
			continue
		}

		list := make([]string, 0, len(remaining))
		for a := range remaining {
			list = append(list, a)
		}

		start := time.Now()
		prices, err := batch.GetPrices(ctx, list)
		latency := time.Since(start)
		if s.metrics != nil {
			s.metrics.FetchLatencySec.WithLabelValues(p.Name()).Observe(latency.Seconds())
		}
		if err != nil {
			s.log.Debug(
				"provider batch fetch failed",
				"provider", p.Name(),
				"latency_ms", latency.Milliseconds(),
				"err", err,
			)
			if s.metrics != nil {
				s.metrics.ProviderErrors.WithLabelValues(p.Name()).Inc()
			}
			continue
		}
		s.log.Debug(
			"provider batch fetch ok",
			"provider", p.Name(),
			"latency_ms", latency.Milliseconds(),
			"requested", len(list),
			"returned", len(prices),
		)

		for a, price := range prices {
			q, err := s.normalizeToINR(ctx, price)
			if err != nil {
				continue
			}

			if s.cache != nil {
				if err := s.cache.SetQuote(ctx, q, s.cfg.PriceTTL); err != nil {
					s.log.Warn("cache set failed", "asset", q.Asset, "err", err)
				}
			}

			out[a] = q
			delete(remaining, a)
		}
	}

	return out
}

func (s *Service) normalizeToINR(ctx context.Context, price provider.Price) (model.Quote, error) {
	if strings.EqualFold(price.Currency, "INR") {
		return model.Quote{
			Asset:     price.Asset,
			Price:     price.Price,
			Currency:  "INR",
			Timestamp: price.Timestamp,
			Source:    price.Source,
		}, nil
	}

	if !strings.EqualFold(price.Currency, "USDT") {
		return model.Quote{}, fmt.Errorf("unsupported currency: %s", price.Currency)
	}

	fx, err := s.getUSDTINR(ctx)
	if err != nil {
		return model.Quote{}, err
	}

	return model.Quote{
		Asset:     price.Asset,
		Price:     price.Price * fx,
		Currency:  "INR",
		Timestamp: price.Timestamp,
		Source:    price.Source,
	}, nil
}

func (s *Service) getUSDTINR(ctx context.Context) (float64, error) {
	const pair = "USDT:INR"
	if s.cache != nil {
		if v, err := s.cache.GetFX(ctx, pair); err == nil && v > 0 {
			return v, nil
		}
	}
	if s.cg == nil {
		return 0, fmt.Errorf("fx rate unavailable")
	}

	start := time.Now()
	v, err := s.cg.GetUSDTINR(ctx)
	if s.metrics != nil {
		s.metrics.FetchLatencySec.WithLabelValues(s.cg.Name() + "_fx").Observe(time.Since(start).Seconds())
	}
	if err != nil {
		if s.metrics != nil {
			s.metrics.ProviderErrors.WithLabelValues(s.cg.Name() + "_fx").Inc()
		}
		return 0, err
	}
	if v <= 0 {
		return 0, fmt.Errorf("invalid fx rate")
	}
	if s.cache != nil {
		_ = s.cache.SetFX(ctx, pair, v, s.cfg.FXCacheTTL)
	}
	return v, nil
}

func (s *Service) isGlitch(old model.Quote, next model.Quote) bool {
	if old.Asset == "" || old.Price <= 0 {
		return false
	}
	if next.Price <= 0 {
		return true
	}

	dt := next.Timestamp.Sub(old.Timestamp)
	if dt < 0 {
		dt = -dt
	}
	if dt > s.cfg.GlitchWindow {
		return false
	}

	pct := math.Abs(next.Price-old.Price) / old.Price
	return pct > s.cfg.GlitchMaxPct
}


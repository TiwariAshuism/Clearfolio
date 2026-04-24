package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/model"
	"github.com/redis/go-redis/v9"
)

var ErrCacheMiss = errors.New("cache miss")

type PriceCache struct {
	rdb *redis.Client
}

func NewPriceCache(rdb *redis.Client) *PriceCache {
	return &PriceCache{rdb: rdb}
}

func priceKey(asset string) string {
	return fmt.Sprintf("price:%s", asset)
}

func priceKeys(assets []string) []string {
	keys := make([]string, 0, len(assets))
	for _, a := range assets {
		keys = append(keys, priceKey(a))
	}
	return keys
}

func fxKey(pair string) string {
	return fmt.Sprintf("fx:%s", pair)
}

func historicalKey(asset string, from string, to string, interval string, convert string) string {
	return fmt.Sprintf("hist:%s:%s:%s:%s:%s", asset, from, to, interval, convert)
}

func (c *PriceCache) GetQuote(ctx context.Context, asset string) (model.Quote, error) {
	raw, err := c.rdb.Get(ctx, priceKey(asset)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return model.Quote{}, ErrCacheMiss
		}
		return model.Quote{}, err
	}

	var q model.Quote
	if err := json.Unmarshal([]byte(raw), &q); err != nil {
		return model.Quote{}, err
	}
	return q, nil
}

func (c *PriceCache) SetQuote(ctx context.Context, q model.Quote, ttl time.Duration) error {
	b, err := json.Marshal(q)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, priceKey(q.Asset), b, ttl).Err()
}

// GetQuotes returns only the quotes present in cache.
// Missing or invalid rows are omitted from the returned map.
func (c *PriceCache) GetQuotes(ctx context.Context, assets []string) (map[string]model.Quote, error) {
	if len(assets) == 0 {
		return map[string]model.Quote{}, nil
	}

	values, err := c.rdb.MGet(ctx, priceKeys(assets)...).Result()
	if err != nil {
		return nil, err
	}

	out := make(map[string]model.Quote, len(values))
	for i, raw := range values {
		if raw == nil {
			continue
		}
		s, ok := raw.(string)
		if !ok || s == "" {
			continue
		}

		var q model.Quote
		if err := json.Unmarshal([]byte(s), &q); err != nil {
			continue
		}
		if q.Asset == "" {
			// Fall back to the requested asset if the cached payload omitted it.
			q.Asset = assets[i]
		}
		out[assets[i]] = q
	}

	return out, nil
}

func (c *PriceCache) GetFX(ctx context.Context, pair string) (float64, error) {
	raw, err := c.rdb.Get(ctx, fxKey(pair)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, ErrCacheMiss
		}
		return 0, err
	}
	var v float64
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return 0, err
	}
	return v, nil
}

func (c *PriceCache) SetFX(ctx context.Context, pair string, value float64, ttl time.Duration) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, fxKey(pair), b, ttl).Err()
}

func (c *PriceCache) GetHistorical(
	ctx context.Context,
	asset string,
	from string,
	to string,
	interval string,
	convert string,
) ([]model.HistoricalPoint, error) {
	raw, err := c.rdb.Get(ctx, historicalKey(asset, from, to, interval, convert)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrCacheMiss
		}
		return nil, err
	}

	var pts []model.HistoricalPoint
	if err := json.Unmarshal([]byte(raw), &pts); err != nil {
		return nil, err
	}
	return pts, nil
}

func (c *PriceCache) SetHistorical(
	ctx context.Context,
	asset string,
	from string,
	to string,
	interval string,
	convert string,
	points []model.HistoricalPoint,
	ttl time.Duration,
) error {
	b, err := json.Marshal(points)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, historicalKey(asset, from, to, interval, convert), b, ttl).Err()
}


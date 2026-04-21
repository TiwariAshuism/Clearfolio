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

func fxKey(pair string) string {
	return fmt.Sprintf("fx:%s", pair)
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


package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/model"
	"github.com/redis/go-redis/v9"
)

type PortfolioCache struct {
	rdb *redis.Client
}

func NewPortfolioCache(rdb *redis.Client) *PortfolioCache {
	if rdb == nil {
		return nil
	}
	return &PortfolioCache{rdb: rdb}
}

func (c *PortfolioCache) key(userID string) string {
	return fmt.Sprintf("portfolio:%s:summary", userID)
}

func (c *PortfolioCache) Get(ctx context.Context, userID string) (*model.PortfolioSummary, bool) {
	if c == nil || c.rdb == nil {
		return nil, false
	}
	raw, err := c.rdb.Get(ctx, c.key(userID)).Bytes()
	if err != nil {
		return nil, false
	}
	var out model.PortfolioSummary
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, false
	}
	return &out, true
}

func (c *PortfolioCache) Set(ctx context.Context, userID string, v *model.PortfolioSummary) {
	if c == nil || c.rdb == nil || v == nil {
		return
	}
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	_ = c.rdb.Set(ctx, c.key(userID), b, 30*time.Second).Err()
}

func (c *PortfolioCache) Invalidate(ctx context.Context, userID string) {
	if c == nil || c.rdb == nil {
		return
	}
	_ = c.rdb.Del(ctx, c.key(userID)).Err()
}

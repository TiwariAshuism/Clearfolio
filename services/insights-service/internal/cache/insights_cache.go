package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/insights-service/internal/model"
	"github.com/redis/go-redis/v9"
)

type InsightsCache struct {
	rdb *redis.Client
}

func NewInsightsCache(rdb *redis.Client) *InsightsCache {
	if rdb == nil {
		return nil
	}
	return &InsightsCache{rdb: rdb}
}

func (c *InsightsCache) key(userID string, typ *string) string {
	if typ == nil || *typ == "" {
		return fmt.Sprintf("insights:%s:all", userID)
	}
	return fmt.Sprintf("insights:%s:type:%s", userID, *typ)
}

func (c *InsightsCache) Get(ctx context.Context, userID string, typ *string) ([]model.Insight, bool) {
	if c == nil || c.rdb == nil {
		return nil, false
	}

	raw, err := c.rdb.Get(ctx, c.key(userID, typ)).Bytes()
	if err != nil {
		return nil, false
	}

	var out []model.Insight
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, false
	}

	return out, true
}

func (c *InsightsCache) Set(ctx context.Context, userID string, typ *string, v []model.Insight) {
	if c == nil || c.rdb == nil {
		return
	}
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	_ = c.rdb.Set(ctx, c.key(userID, typ), b, 30*time.Second).Err()
}

func (c *InsightsCache) InvalidateUser(ctx context.Context, userID string) {
	if c == nil || c.rdb == nil {
		return
	}
	pattern := fmt.Sprintf("insights:%s:*", userID)
	iter := c.rdb.Scan(ctx, 0, pattern, 200).Iterator()
	for iter.Next(ctx) {
		_ = c.rdb.Del(ctx, iter.Val()).Err()
	}
	_ = iter.Err()
}

package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// SummaryCache caches hot tax summary endpoints to protect Postgres during
// bursty dashboard traffic.
type SummaryCache struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewSummaryCache(rdb *redis.Client, ttl time.Duration) *SummaryCache {
	if rdb == nil {
		return nil
	}
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	return &SummaryCache{rdb: rdb, ttl: ttl}
}

func (c *SummaryCache) key(userID string, kind string, year int, basis string) string {
	return fmt.Sprintf("tax:%s:%s:%d:%s", userID, kind, year, basis)
}

func (c *SummaryCache) Get(ctx context.Context, userID string, kind string, year int, basis string) (map[string]any, bool) {
	if c == nil || c.rdb == nil {
		return nil, false
	}
	raw, err := c.rdb.Get(ctx, c.key(userID, kind, year, basis)).Bytes()
	if err != nil {
		return nil, false
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, false
	}
	return out, true
}

func (c *SummaryCache) Set(ctx context.Context, userID string, kind string, year int, basis string, payload map[string]any) {
	if c == nil || c.rdb == nil || payload == nil {
		return
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	_ = c.rdb.Set(ctx, c.key(userID, kind, year, basis), b, c.ttl).Err()
}

func (c *SummaryCache) InvalidateUser(ctx context.Context, userID string) {
	if c == nil || c.rdb == nil {
		return
	}
	pattern := fmt.Sprintf("tax:%s:*", userID)
	iter := c.rdb.Scan(ctx, 0, pattern, 500).Iterator()
	for iter.Next(ctx) {
		_ = c.rdb.Del(ctx, iter.Val()).Err()
	}
}


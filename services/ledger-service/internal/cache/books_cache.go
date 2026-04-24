package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type BooksCache struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewBooksCache(rdb *redis.Client, ttl time.Duration) *BooksCache {
	if rdb == nil {
		return nil
	}
	if ttl <= 0 {
		ttl = 15 * time.Second
	}
	return &BooksCache{rdb: rdb, ttl: ttl}
}

func (c *BooksCache) key(userID string, bucket string, from string, to string, asset string, source string) string {
	return fmt.Sprintf("books:%s:summary:%s:%s:%s:%s:%s", userID, bucket, from, to, asset, source)
}

func (c *BooksCache) Get(ctx context.Context, userID string, bucket string, from string, to string, asset string, source string) (*map[string]any, bool) {
	if c == nil || c.rdb == nil {
		return nil, false
	}
	raw, err := c.rdb.Get(ctx, c.key(userID, bucket, from, to, asset, source)).Bytes()
	if err != nil {
		return nil, false
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, false
	}
	return &out, true
}

func (c *BooksCache) Set(ctx context.Context, userID string, bucket string, from string, to string, asset string, source string, payload map[string]any) {
	if c == nil || c.rdb == nil || payload == nil {
		return
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	_ = c.rdb.Set(ctx, c.key(userID, bucket, from, to, asset, source), b, c.ttl).Err()
}

func (c *BooksCache) InvalidateUser(ctx context.Context, userID string) {
	if c == nil || c.rdb == nil {
		return
	}
	pattern := fmt.Sprintf("books:%s:*", userID)
	iter := c.rdb.Scan(ctx, 0, pattern, 500).Iterator()
	for iter.Next(ctx) {
		_ = c.rdb.Del(ctx, iter.Val()).Err()
	}
}


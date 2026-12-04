package utils

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct{ R *redis.Client }

// GetJSON ...
func (c Cache) GetJSON(ctx context.Context, key string, dst interface{}) (bool, error) {
	if c.R == nil {
		return false, nil
	}
	b, err := c.R.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return false, nil
		}
		return false, err
	}
	return true, json.Unmarshal(b, dst)
}

// SetJSON ...
func (c Cache) SetJSON(ctx context.Context, key string, v interface{}, ttl time.Duration) error {
	if c.R == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return c.R.Set(ctx, key, b, ttl).Err()
}

// Del ...
func (c Cache) Del(ctx context.Context, keys ...string) {
	if c.R == nil || len(keys) == 0 {
		return
	}
	_ = c.R.Del(ctx, keys...).Err()
}

// DelPattern ...
func (c Cache) DelPattern(ctx context.Context, pattern string) {
	if c.R == nil {
		return
	}
	iter := c.R.Scan(ctx, 0, pattern, 1000).Iterator()
	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
		if len(keys) >= 1000 {
			_ = c.R.Del(ctx, keys...).Err()
			keys = keys[:0]
		}
	}
	if len(keys) > 0 {
		_ = c.R.Del(ctx, keys...).Err()
	}
}

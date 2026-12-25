package cache

import (
	"context"
	"time"
)
import goredis "github.com/redis/go-redis/v9"

const DefaultTTL = 24 * time.Hour

type ShortURLCache struct {
	rdb    goredis.Cmdable
	prefix string
}

func NewShortURLCache(rdb goredis.Cmdable, prefix string) *ShortURLCache {
	if prefix == "" {
		prefix = "shorturl_"
	}

	return &ShortURLCache{
		rdb:    rdb,
		prefix: prefix,
	}
}

func (s *ShortURLCache) Get(ctx context.Context, key string) (string, error) {
	return s.rdb.Get(ctx, s.prefix+key).Result()
}

func (s *ShortURLCache) Set(ctx context.Context, key, val string, ttl time.Duration) error {
	return s.rdb.Set(ctx, s.prefix+key, val, ttl).Err()
}

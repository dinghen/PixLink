package cache

import (
	"context"
	"time"
)
import goredis "github.com/redis/go-redis/v9"

const DefaultTTL = 24 * time.Hour

type ShortURlCache struct {
	rdb    goredis.Cmdable
	prefix string
}

func NewShortURLCache(rdb goredis.Cmdable, prefix string) *ShortURlCache {
	if prefix == "" {
		prefix = "shorturl_"
	}

	return &ShortURlCache{
		rdb:    rdb,
		prefix: prefix,
	}
}

func (s *ShortURlCache) Get(ctx context.Context, key string) (string, error) {
	return s.rdb.Get(ctx, s.prefix+key).Result()
}

func (s *ShortURlCache) Set(ctx context.Context, key, val string, ttl time.Duration) error {
	return s.rdb.Set(ctx, key, val, ttl).Err()
}

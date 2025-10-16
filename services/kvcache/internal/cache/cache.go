package cache

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/rs/zerolog"

	"github.com/hydraserve/services/kvcache/internal/config"
)

type Cache struct {
	redis  *redis.Client
	config *config.Config
	logger zerolog.Logger
}

func New(rdb *redis.Client, cfg *config.Config, log zerolog.Logger) *Cache {
	return &Cache{
		redis:  rdb,
		config: cfg,
		logger: log,
	}
}

func (c *Cache) Get(ctx context.Context, key string) ([]byte, bool, error) {
	val, err := c.redis.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return val, true, nil
}

func (c *Cache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return c.redis.Set(ctx, key, value, ttl).Err()
}

func (c *Cache) Delete(ctx context.Context, key string) error {
	return c.redis.Del(ctx, key).Err()
}

func (c *Cache) Close() error {
	return c.redis.Close()
}

func (c *Cache) GetStats(ctx context.Context) (map[string]interface{}, error) {
	info, err := c.redis.Info(ctx).Result()
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"info": info,
	}, nil
}


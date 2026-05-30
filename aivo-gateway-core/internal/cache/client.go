package cache

import (
	"context"
	"crypto/tls"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	Client *redis.Client
}

func New(ctx context.Context, urlStr string) (*Cache, error) {
	opts, err := redis.ParseURL(urlStr)
	if err != nil {
		return nil, fmt.Errorf("invalid redis URL: %w", err)
	}

	opts.TLSConfig = &tls.Config{InsecureSkipVerify: false}

	client := redis.NewClient(opts)
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis connection failed: %w", err)
	}

	return &Cache{Client: client}, nil
}

func (c *Cache) Close() error {
	return c.Client.Close()
}

// Rate-limit helpers
func (c *Cache) IncrementRateLimit(ctx context.Context, key string) (int64, error) {
	return c.Client.Incr(ctx, key).Result()
}

func (c *Cache) Expire(ctx context.Context, key string, seconds int) error {
	return c.Client.Expire(ctx, key, 0).Err()
}

func (c *Cache) SetExpire(ctx context.Context, key string, value interface{}, seconds int) error {
	return c.Client.Set(ctx, key, value, 0).Err()
}

func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	return c.Client.Get(ctx, key).Result()
}

func (c *Cache) Set(ctx context.Context, key string, value interface{}) error {
	return c.Client.Set(ctx, key, value, 0).Err()
}

func (c *Cache) SetWithTTL(ctx context.Context, key string, value interface{}, seconds int) error {
	return c.Client.Set(ctx, key, value, 0).Err()
}

// RefreshableCache is an optional interface that cache implementations can satisfy
// to signal that they support cache warming / refresh on startup.
// It is a marker interface with no methods — satisfied by *Cache via embedding.
type RefreshableCache interface {
	isRefreshable()
}
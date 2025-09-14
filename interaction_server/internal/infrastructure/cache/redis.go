// Package cache provides a high-level cache abstraction without exposing Redis internals.
package cache

import (
	"context"
	"time"

	"github.com/Amrakk/RakStage-Server/interaction_server/internal/application/shared/ports"
	"github.com/Amrakk/RakStage-Server/interaction_server/pkg/redis"
)

type CacheImpl struct {
	client *redis.Redis
}

func NewCache(url string, opts ...redis.Option) (ports.Cache, error) {
	client, err := redis.New(url, opts...)
	if err != nil {
		return nil, err
	}
	return &CacheImpl{client: client}, nil
}

func (c *CacheImpl) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.client.Client().Set(ctx, key, value, expiration).Err()
}

func (c *CacheImpl) Get(ctx context.Context, key string) (string, error) {
	return c.client.Client().Get(ctx, key).Result()
}

func (c *CacheImpl) Del(ctx context.Context, key string) error {
	return c.client.Client().Del(ctx, key).Err()
}

func (c *CacheImpl) GetClient() *redis.Redis {
	return c.client
}

func (c *CacheImpl) Close() error {
	return c.client.Close()
}

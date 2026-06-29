package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/vidhidoshi/distributed-url-shortener/internal/domain"
)

// CacheRepository implements domain.CacheRepository using Redis.
type CacheRepository struct {
	rdb *redis.Client
	ttl time.Duration
}

// NewCacheRepository returns a new CacheRepository.
func NewCacheRepository(rdb *redis.Client, ttl time.Duration) *CacheRepository {
	return &CacheRepository{
		rdb: rdb,
		ttl: ttl,
	}
}

// Set serializes the URL model to JSON and caches it in Redis.
func (c *CacheRepository) Set(ctx context.Context, key string, url *domain.URL) error {
	data, err := json.Marshal(url)
	if err != nil {
		return fmt.Errorf("failed to marshal cache data: %w", err)
	}

	expiration := c.ttl
	if url.ExpiresAt != nil {
		timeToLive := time.Until(*url.ExpiresAt)
		if timeToLive <= 0 {
			return nil // Already expired, skip caching
		}
		if timeToLive < expiration {
			expiration = timeToLive
		}
	}

	err = c.rdb.Set(ctx, "url:"+key, data, expiration).Err()
	if err != nil {
		return fmt.Errorf("failed to cache value: %w", err)
	}
	return nil
}

// Get fetches the URL model from Redis cache.
func (c *CacheRepository) Get(ctx context.Context, key string) (*domain.URL, error) {
	val, err := c.rdb.Get(ctx, "url:"+key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, domain.ErrURLNotFound
		}
		return nil, fmt.Errorf("failed to query cache: %w", err)
	}

	var url domain.URL
	if err := json.Unmarshal([]byte(val), &url); err != nil {
		return nil, fmt.Errorf("failed to decode cache data: %w", err)
	}

	return &url, nil
}

// Delete removes a URL from the Redis cache.
func (c *CacheRepository) Delete(ctx context.Context, key string) error {
	err := c.rdb.Del(ctx, "url:"+key).Err()
	if err != nil {
		return fmt.Errorf("failed to invalidate cache: %w", err)
	}
	return nil
}

// GetNextSequence increments a global counter in Redis and returns the new value.
func (c *CacheRepository) GetNextSequence(ctx context.Context) (uint64, error) {
	val, err := c.rdb.Incr(ctx, "url:counter").Result()
	if err != nil {
		return 0, fmt.Errorf("failed to increment sequence: %w", err)
	}
	return uint64(val), nil
}

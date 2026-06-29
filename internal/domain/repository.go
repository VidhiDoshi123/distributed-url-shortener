package domain

import (
	"context"
)

// URLRepository defines the data store operations for URLs and analytics.
type URLRepository interface {
	Create(ctx context.Context, url *URL) error
	GetByShortKey(ctx context.Context, shortKey string) (*URL, error)
	GetByAlias(ctx context.Context, alias string) (*URL, error)
	SaveClick(ctx context.Context, click *Click) error
	GetAnalytics(ctx context.Context, shortKey string) (int64, []*Click, error)
}

// CacheRepository defines the memory-store caching operations.
type CacheRepository interface {
	Set(ctx context.Context, key string, url *URL) error
	Get(ctx context.Context, key string) (*URL, error)
	Delete(ctx context.Context, key string) error
	GetNextSequence(ctx context.Context) (uint64, error)
}

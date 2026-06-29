package usecase

import (
	"context"
	"crypto/rand"
	"math/big"
	"time"

	"github.com/vidhidoshi/distributed-url-shortener/internal/domain"
	"github.com/vidhidoshi/distributed-url-shortener/pkg/base62"
)

// ShortenerUseCase coordinates the business logic for creating and resolving short URLs.
type ShortenerUseCase struct {
	repo  domain.URLRepository
	cache domain.CacheRepository
}

// NewShortenerUseCase instantiates a new ShortenerUseCase.
func NewShortenerUseCase(repo domain.URLRepository, cache domain.CacheRepository) *ShortenerUseCase {
	return &ShortenerUseCase{
		repo:  repo,
		cache: cache,
	}
}

// Shorten creates a shortened key for a long URL or sets a custom alias.
func (uc *ShortenerUseCase) Shorten(ctx context.Context, longURL string, customAlias string, expiresAt *time.Time) (*domain.URL, error) {
	urlObj := &domain.URL{
		LongURL:   longURL,
		CreatedAt: time.Now(),
		ExpiresAt: expiresAt,
	}

	if err := urlObj.Validate(); err != nil {
		return nil, err
	}

	// Case 1: Custom Alias is requested
	if customAlias != "" {
		urlObj.ShortKey = customAlias
		urlObj.Alias = customAlias

		// Check database uniqueness
		existing, err := uc.repo.GetByAlias(ctx, customAlias)
		if err == nil && existing != nil {
			return nil, domain.ErrAliasConflict
		}

		err = uc.repo.Create(ctx, urlObj)
		if err != nil {
			return nil, err
		}

		// Write to cache asynchronously to keep latency low (optional, but let's block to guarantee consistency)
		_ = uc.cache.Set(ctx, customAlias, urlObj)
		return urlObj, nil
	}

	// Case 2: Auto-generate ShortKey via sequence counter
	var shortKey string
	if seq, err := uc.cache.GetNextSequence(ctx); err == nil {
		// Offset sequence to generate a 5+ character key from the start
		shortKey = base62.Encode(seq + 10000000)
	} else {
		// Fallback to random secure string if cache sequence fails
		randomKey, err := generateRandomKey(6)
		if err != nil {
			return nil, err
		}
		shortKey = randomKey
	}

	urlObj.ShortKey = shortKey

	// Save to persistent database
	if err := uc.repo.Create(ctx, urlObj); err != nil {
		return nil, err
	}

	// Populate cache
	_ = uc.cache.Set(ctx, shortKey, urlObj)

	return urlObj, nil
}

// Resolve matches a short key or alias to its original URL, leveraging cache.
func (uc *ShortenerUseCase) Resolve(ctx context.Context, shortKeyOrAlias string) (*domain.URL, error) {
	// 1. Check Redis Cache
	if cachedURL, err := uc.cache.Get(ctx, shortKeyOrAlias); err == nil {
		if cachedURL.IsExpired() {
			_ = uc.cache.Delete(ctx, shortKeyOrAlias)
			return nil, domain.ErrURLExpired
		}
		return cachedURL, nil
	}

	// 2. Query Postgres (By ShortKey)
	urlObj, err := uc.repo.GetByShortKey(ctx, shortKeyOrAlias)
	if err != nil {
		// Try Querying Postgres (By Custom Alias)
		urlObj, err = uc.repo.GetByAlias(ctx, shortKeyOrAlias)
		if err != nil {
			return nil, err
		}
	}

	// 3. Check expiration status
	if urlObj.IsExpired() {
		return nil, domain.ErrURLExpired
	}

	// 4. Update Redis Cache
	_ = uc.cache.Set(ctx, shortKeyOrAlias, urlObj)

	return urlObj, nil
}

func generateRandomKey(length int) (string, error) {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			return "", err
		}
		result[i] = chars[num.Int64()]
	}
	return string(result), nil
}

package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/vidhidoshi/distributed-url-shortener/internal/domain"
)

func TestShortenerUseCase_Shorten(t *testing.T) {
	repo := domain.NewMockURLRepository()
	cache := domain.NewMockCacheRepository()
	uc := NewShortenerUseCase(repo, cache)

	// Test case 1: successful shorten with auto key
	urlObj, err := uc.Shorten(context.Background(), "https://example.com/hello", "", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if urlObj.ShortKey == "" {
		t.Errorf("expected generated short key, got empty string")
	}
	if urlObj.LongURL != "https://example.com/hello" {
		t.Errorf("expected long url %s, got %s", "https://example.com/hello", urlObj.LongURL)
	}

	// Test case 2: custom alias conflict
	repo.GetByAliasVal = &domain.URL{ShortKey: "custom", Alias: "custom"}
	_, err = uc.Shorten(context.Background(), "https://example.com/conflict", "custom", nil)
	if !errors.Is(err, domain.ErrAliasConflict) {
		t.Errorf("expected alias conflict error, got: %v", err)
	}

	// Test case 3: invalid long url
	_, err = uc.Shorten(context.Background(), "invalid-url", "", nil)
	if !errors.Is(err, domain.ErrInvalidURL) {
		t.Errorf("expected invalid URL error, got: %v", err)
	}
}

func TestShortenerUseCase_Resolve(t *testing.T) {
	repo := domain.NewMockURLRepository()
	cache := domain.NewMockCacheRepository()
	uc := NewShortenerUseCase(repo, cache)

	// Pre-populate data
	u := &domain.URL{
		ShortKey:  "key123",
		LongURL:   "https://google.com",
		CreatedAt: time.Now(),
	}
	_ = repo.Create(context.Background(), u)

	// Resolve missing from cache, hits DB and caches it
	resolved, err := uc.Resolve(context.Background(), "key123")
	if err != nil {
		t.Fatalf("unexpected error resolving: %v", err)
	}
	if resolved.LongURL != u.LongURL {
		t.Errorf("expected long url %s, got %s", u.LongURL, resolved.LongURL)
	}

	// Resolve again, should hit cache
	repo.URLs = make(map[string]*domain.URL) // clear DB urls
	resolvedCached, err := uc.Resolve(context.Background(), "key123")
	if err != nil {
		t.Fatalf("unexpected error resolving from cache: %v", err)
	}
	if resolvedCached.LongURL != u.LongURL {
		t.Errorf("expected cached long url %s, got %s", u.LongURL, resolvedCached.LongURL)
	}

	// Expiration check
	pastTime := time.Now().Add(-1 * time.Hour)
	expiredURL := &domain.URL{
		ShortKey:  "expired",
		LongURL:   "https://expired.com",
		CreatedAt: time.Now().Add(-2 * time.Hour),
		ExpiresAt: &pastTime,
	}
	_ = cache.Set(context.Background(), "expired", expiredURL)

	_, err = uc.Resolve(context.Background(), "expired")
	if !errors.Is(err, domain.ErrURLExpired) {
		t.Errorf("expected URL expired error, got: %v", err)
	}
}

func TestShortenerUseCase_Shorten_RandomFallback(t *testing.T) {
	repo := domain.NewMockURLRepository()
	cache := domain.NewMockCacheRepository()
	cache.SeqErr = errors.New("redis error simulation")

	uc := NewShortenerUseCase(repo, cache)

	urlObj, err := uc.Shorten(context.Background(), "https://example.com/fallback", "", nil)
	if err != nil {
		t.Fatalf("unexpected error during fallback: %v", err)
	}

	if len(urlObj.ShortKey) != 6 {
		t.Errorf("expected random key length 6, got %d", len(urlObj.ShortKey))
	}
}

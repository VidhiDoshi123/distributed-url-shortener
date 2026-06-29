package redis

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/vidhidoshi/distributed-url-shortener/internal/domain"
)

func TestCacheRepository_SetAndGet(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	repo := NewCacheRepository(rdb, 1*time.Hour)

	urlObj := &domain.URL{
		ID:        1,
		ShortKey:  "mykey",
		LongURL:   "https://example.com/long",
		CreatedAt: time.Now().Truncate(time.Second), // JSON marshaling drops sub-second precisions
	}

	ctx := context.Background()

	// 1. Set cache
	err = repo.Set(ctx, "mykey", urlObj)
	if err != nil {
		t.Fatalf("failed to set cache: %v", err)
	}

	// 2. Get cache
	cached, err := repo.Get(ctx, "mykey")
	if err != nil {
		t.Fatalf("failed to get from cache: %v", err)
	}

	if cached.LongURL != urlObj.LongURL {
		t.Errorf("expected long url %s, got %s", urlObj.LongURL, cached.LongURL)
	}

	// 3. Delete cache
	err = repo.Delete(ctx, "mykey")
	if err != nil {
		t.Fatalf("failed to delete from cache: %v", err)
	}

	_, err = repo.Get(ctx, "mykey")
	if err != domain.ErrURLNotFound {
		t.Errorf("expected ErrURLNotFound, got %v", err)
	}
}

func TestCacheRepository_GetNextSequence(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	repo := NewCacheRepository(rdb, 1*time.Hour)

	ctx := context.Background()

	seq1, err := repo.GetNextSequence(ctx)
	if err != nil {
		t.Fatalf("failed to get sequence: %v", err)
	}

	seq2, err := repo.GetNextSequence(ctx)
	if err != nil {
		t.Fatalf("failed to get sequence: %v", err)
	}

	if seq1 != 1 || seq2 != 2 {
		t.Errorf("expected sequences 1 and 2, got %d and %d", seq1, seq2)
	}
}

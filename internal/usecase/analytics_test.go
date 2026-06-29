package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/vidhidoshi/distributed-url-shortener/internal/domain"
)

func TestAnalyticsUseCase_GetStats(t *testing.T) {
	repo := domain.NewMockURLRepository()
	uc := NewAnalyticsUseCase(repo, 10, 1)
	defer uc.Close()

	// Pre-populate click data
	clickObj := &domain.Click{ShortKey: "statKey", ClickedAt: time.Now()}
	_ = repo.SaveClick(context.Background(), clickObj)

	count, _, err := uc.GetStats(context.Background(), "statKey")
	if err != nil {
		t.Fatalf("failed to fetch stats: %v", err)
	}
	if count != 1 {
		t.Errorf("expected count 1, got %d", count)
	}
}

func TestAnalyticsUseCase_TrackClick_FullQueue(t *testing.T) {
	repo := domain.NewMockURLRepository()
	// Initialize with zero workers and zero buffer capacity to force immediate drops
	uc := NewAnalyticsUseCase(repo, 0, 0)
	defer uc.Close()

	// Verification: should execute instantly, drop the log, and not block execution thread
	uc.TrackClick(context.Background(), "dropKey", "127.0.0.1", "Mozilla", "")
}

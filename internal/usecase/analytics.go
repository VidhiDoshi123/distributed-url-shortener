package usecase

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/vidhidoshi/distributed-url-shortener/internal/domain"
)

// AnalyticsUseCase manages tracking of URL clicks asynchronously.
type AnalyticsUseCase struct {
	repo      domain.URLRepository
	clickChan chan *domain.Click
	wg        sync.WaitGroup
}

// NewAnalyticsUseCase creates a new AnalyticsUseCase and spins up background worker goroutines.
func NewAnalyticsUseCase(repo domain.URLRepository, bufferSize int, workers int) *AnalyticsUseCase {
	uc := &AnalyticsUseCase{
		repo:      repo,
		clickChan: make(chan *domain.Click, bufferSize),
	}

	for i := 0; i < workers; i++ {
		uc.wg.Add(1)
		go uc.startWorker()
	}

	return uc
}

// TrackClick queues a click analytics event to the background channel to avoid blocking redirection.
func (uc *AnalyticsUseCase) TrackClick(ctx context.Context, shortKey string, ip, userAgent, referer string) {
	click := &domain.Click{
		ShortKey:  shortKey,
		ClickedAt: time.Now(),
		IP:        ip,
		UserAgent: userAgent,
		Referer:   referer,
	}

	select {
	case uc.clickChan <- click:
		// Queued successfully
	default:
		// Queue is full, drop click to prevent memory exhaustion and REST response delays
		log.Printf("Warning: Analytics click queue full. Dropped click event for: %s", shortKey)
	}
}

// GetStats returns the click count and historical logs for a given key.
func (uc *AnalyticsUseCase) GetStats(ctx context.Context, shortKey string) (int64, []*domain.Click, error) {
	return uc.repo.GetAnalytics(ctx, shortKey)
}

// Close closes the queue channel gracefully.
func (uc *AnalyticsUseCase) Close() {
	close(uc.clickChan)
	uc.wg.Wait()
}

func (uc *AnalyticsUseCase) startWorker() {
	defer uc.wg.Done()
	for click := range uc.clickChan {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := uc.repo.SaveClick(ctx, click)
		cancel()
		if err != nil {
			log.Printf("Error in background worker saving click: %v", err)
		}
	}
}

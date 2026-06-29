package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/vidhidoshi/distributed-url-shortener/internal/domain"
	"github.com/vidhidoshi/distributed-url-shortener/internal/usecase"
)

func TestHandler_Shorten(t *testing.T) {
	repo := domain.NewMockURLRepository()
	cache := domain.NewMockCacheRepository()
	shortener := usecase.NewShortenerUseCase(repo, cache)
	analytics := usecase.NewAnalyticsUseCase(repo, 100, 2)
	defer analytics.Close()

	h := NewHandler(shortener, analytics, "http://localhost/")

	reqBody := `{"long_url": "https://example.com", "custom_alias": "myalias"}`
	req, err := http.NewRequest("POST", "/api/v1/shorten", bytes.NewBufferString(reqBody))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	h.Shorten(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var resp shortenResp
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}

	if resp.ShortKey != "myalias" {
		t.Errorf("expected short key 'myalias', got '%s'", resp.ShortKey)
	}
}

func TestHandler_RedirectAndAnalytics(t *testing.T) {
	repo := domain.NewMockURLRepository()
	cache := domain.NewMockCacheRepository()
	shortener := usecase.NewShortenerUseCase(repo, cache)
	analytics := usecase.NewAnalyticsUseCase(repo, 100, 2)
	defer analytics.Close()

	u := &domain.URL{
		ShortKey:  "rkey",
		LongURL:   "https://redirect-target.com",
		CreatedAt: time.Now(),
	}
	_ = repo.Create(context.Background(), u)

	h := NewHandler(shortener, analytics, "http://localhost/")

	r := mux.NewRouter()
	r.HandleFunc("/{shortKey}", h.Redirect).Methods("GET")

	req, err := http.NewRequest("GET", "/rkey", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusFound)
	}

	if location := rr.Header().Get("Location"); location != "https://redirect-target.com" {
		t.Errorf("handler returned wrong location header: got %v want %v", location, "https://redirect-target.com")
	}

	time.Sleep(20 * time.Millisecond) // let workers flush channel

	count, _, err := repo.GetAnalytics(context.Background(), "rkey")
	if err != nil {
		t.Fatalf("failed to fetch analytics: %v", err)
	}
	if count != 1 {
		t.Errorf("expected click count 1, got %d", count)
	}
}

func TestHandler_ConcurrencyLoad(t *testing.T) {
	repo := domain.NewMockURLRepository()
	cache := domain.NewMockCacheRepository()
	shortener := usecase.NewShortenerUseCase(repo, cache)
	analytics := usecase.NewAnalyticsUseCase(repo, 1000, 10)
	defer analytics.Close()

	u := &domain.URL{
		ShortKey:  "sharedkey",
		LongURL:   "https://concurrency-target.com",
		CreatedAt: time.Now(),
	}
	_ = repo.Create(context.Background(), u)

	h := NewHandler(shortener, analytics, "http://localhost/")
	r := mux.NewRouter()
	r.HandleFunc("/{shortKey}", h.Redirect).Methods("GET")

	const concurrencyCount = 100
	var wg sync.WaitGroup

	for i := 0; i < concurrencyCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req, err := http.NewRequest("GET", "/sharedkey", nil)
			if err != nil {
				t.Errorf("failed to create http request: %v", err)
				return
			}
			rr := httptest.NewRecorder()
			r.ServeHTTP(rr, req)
			if rr.Code != http.StatusFound {
				t.Errorf("unexpected status code: got %d", rr.Code)
			}
		}()
	}

	wg.Wait()
	time.Sleep(50 * time.Millisecond)

	count, _, err := repo.GetAnalytics(context.Background(), "sharedkey")
	if err != nil {
		t.Fatalf("failed to fetch analytics: %v", err)
	}
	if count != concurrencyCount {
		t.Errorf("expected click count %d, got %d", concurrencyCount, count)
	}
}

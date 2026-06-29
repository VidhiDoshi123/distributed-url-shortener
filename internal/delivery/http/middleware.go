package http

import (
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"
	"github.com/vidhidoshi/distributed-url-shortener/internal/infrastructure/logger"
	"github.com/vidhidoshi/distributed-url-shortener/internal/infrastructure/redis"
)

// Middleware structure orchestrates HTTP intermediate request handlers.
type Middleware struct {
	log     *logger.Logger
	limiter *redis.RateLimiter
	rpm     int
}

// NewMiddleware creates a new HTTP Middleware manager.
func NewMiddleware(log *logger.Logger, limiter *redis.RateLimiter, rpm int) *Middleware {
	return &Middleware{
		log:     log,
		limiter: limiter,
		rpm:     rpm,
	}
}

// Logging records request path, methods, duration, status, and IP.
func (m *Middleware) Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rw, r)

		m.log.Info("HTTP Request",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", rw.statusCode),
			zap.Duration("duration", time.Since(start)),
			zap.String("ip", r.RemoteAddr),
		)
	})
}

// RateLimit filters incoming IPs using the Redis sliding-window count.
func (m *Middleware) RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			ip = forwarded
		}

		allowed, err := m.limiter.Allow(r.Context(), ip, m.rpm)
		if err != nil {
			m.log.Error("Rate limiter check failed", zap.Error(err))
			next.ServeHTTP(w, r) // Fail-open to avoid service outage
			return
		}

		if !allowed {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error": "rate limit exceeded"}`))
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Recovery handles panics gracefully and logs the stack traces.
func (m *Middleware) Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				err, ok := rec.(error)
				if !ok {
					err = fmt.Errorf("%v", rec)
				}
				m.log.Error("HTTP request panic recovered", zap.Error(err))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error": "internal server error"}`))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

package grpc

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	"github.com/vidhidoshi/distributed-url-shortener/internal/infrastructure/logger"
	"github.com/vidhidoshi/distributed-url-shortener/internal/infrastructure/redis"
)

// Interceptor manages gRPC request filters.
type Interceptor struct {
	log     *logger.Logger
	limiter *redis.RateLimiter
	rpm     int
}

// NewInterceptor constructs a new Interceptor instance.
func NewInterceptor(log *logger.Logger, limiter *redis.RateLimiter, rpm int) *Interceptor {
	return &Interceptor{
		log:     log,
		limiter: limiter,
		rpm:     rpm,
	}
}

// Logging records the invocation details of gRPC unary calls.
func (i *Interceptor) Logging() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		duration := time.Since(start)

		code := codes.OK
		if err != nil {
			if s, ok := status.FromError(err); ok {
				code = s.Code()
			} else {
				code = codes.Unknown
			}
		}

		i.log.Info("gRPC Request",
			zap.String("method", info.FullMethod),
			zap.String("code", code.String()),
			zap.Duration("duration", duration),
		)

		return resp, err
	}
}

// RateLimit intercepts gRPC requests to enforce IP-based rate limiting.
func (i *Interceptor) RateLimit() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		clientID := "unknown"
		if p, ok := peer.FromContext(ctx); ok {
			clientID = p.Addr.String()
		}
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if ips := md.Get("x-forwarded-for"); len(ips) > 0 {
				clientID = ips[0]
			}
		}

		allowed, err := i.limiter.Allow(ctx, clientID, i.rpm)
		if err != nil {
			i.log.Error("gRPC rate limiter check failed", zap.Error(err))
			return handler(ctx, req) // Fail-open
		}

		if !allowed {
			return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded")
		}

		return handler(ctx, req)
	}
}

// Recovery intercepts panic crashes and responds with gRPC status codes.
func (i *Interceptor) Recovery() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		defer func() {
			if rec := recover(); rec != nil {
				pErr, ok := rec.(error)
				if !ok {
					pErr = fmt.Errorf("%v", rec)
				}
				i.log.Error("gRPC panic recovered", zap.Error(pErr))
				err = status.Error(codes.Internal, "internal server error")
			}
		}()
		return handler(ctx, req)
	}
}

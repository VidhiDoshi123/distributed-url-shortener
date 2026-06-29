package redis

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimiter manages API access throttling.
type RateLimiter struct {
	rdb *redis.Client
}

// NewRateLimiter initializes a Redis-backed rate limiter.
func NewRateLimiter(rdb *redis.Client) *RateLimiter {
	return &RateLimiter{rdb: rdb}
}

// Allow returns true if the client has not exceeded the limit within a 1-minute window.
func (rl *RateLimiter) Allow(ctx context.Context, clientID string, limit int) (bool, error) {
	key := fmt.Sprintf("rate_limit:%s", clientID)
	now := time.Now()
	nowMs := now.UnixNano() / int64(time.Millisecond)
	clearBefore := now.Add(-1 * time.Minute).UnixNano() / int64(time.Millisecond)

	// Pipeline commands for sliding-window log transaction
	pipe := rl.rdb.TxPipeline()
	pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(clearBefore, 10))
	pipe.ZCard(ctx, key)
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(nowMs), Member: strconv.FormatInt(nowMs, 10)})
	pipe.Expire(ctx, key, time.Minute)

	cmds, err := pipe.Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to execute pipeline commands: %w", err)
	}

	zcardCmd, ok := cmds[1].(*redis.IntCmd)
	if !ok {
		return false, fmt.Errorf("invalid response casting command type")
	}

	count, err := zcardCmd.Result()
	if err != nil {
		return false, fmt.Errorf("failed to extract request count: %w", err)
	}

	// If request count exceeds capacity, deny access
	if int(count) >= limit {
		return false, nil
	}

	return true, nil
}

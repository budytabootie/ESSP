package middleware

import (
	"context"
	"sync"
	"time"

	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/redis/go-redis/v9"
)

// RateLimiter implements token bucket rate limiting
type RateLimiter struct {
	redis   *redis.Client
	db      *database.Pool
	log     *logger.Logger
	local   *localLimiter
	config  RateLimitConfig
}

type RateLimitConfig struct {
	Enabled           bool
	RequestsPerMinute int
	Burst             int
}

// localLimiter is an in-memory fallback when Redis is unavailable
type localLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*tokenBucket
	cleanup  *time.Ticker
}

type tokenBucket struct {
	tokens     float64
	lastRefill time.Time
	rate       float64 // tokens per second
	capacity   float64
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(redisClient *redis.Client, db *database.Pool, log *logger.Logger, cfg RateLimitConfig) *RateLimiter {
	rl := &RateLimiter{
		redis:  redisClient,
		db:     db,
		log:    log,
		config: cfg,
		local: &localLimiter{
			buckets: make(map[string]*tokenBucket),
			cleanup: time.NewTicker(5 * time.Minute),
		},
	}

	// Start cleanup goroutine for local limiter
	go rl.local.cleanupLoop()

	return rl
}

// Allow checks if a request is allowed and returns (allowed, retryAfter)
func (rl *RateLimiter) Allow(key string) (bool, string) {
	if !rl.config.Enabled {
		return true, ""
	}

	// Try Redis first
	if rl.redis != nil {
		allowed, retryAfter := rl.allowRedis(key)
		if retryAfter != "" || allowed {
			return allowed, retryAfter
		}
		// Fall through to local if Redis error
	}

	// Fallback to local limiter
	return rl.local.allow(key, rl.config.RequestsPerMinute, rl.config.Burst)
}

func (rl *RateLimiter) allowRedis(key string) (bool, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// Use sliding window with Redis sorted set
	now := time.Now().UnixMilli()
	windowStart := now - 60000 // 1 minute window

	// Remove old entries
	rl.redis.ZRemRangeByScore(ctx, "ratelimit:"+key, "0", string(rune(windowStart)))

	// Count current requests
	count, err := rl.redis.ZCard(ctx, "ratelimit:"+key).Result()
	if err != nil {
		rl.log.Warn("redis rate limit error", "error", err.Error())
		return false, "" // Fallback to local
	}

	if count >= int64(rl.config.RequestsPerMinute) {
		// Get oldest entry to calculate retry-after
		oldest, _ := rl.redis.ZRange(ctx, "ratelimit:"+key, 0, 0).Result()
		if len(oldest) > 0 {
			oldestTime := parseInt64(oldest[0])
			retryAfter := time.Until(time.UnixMilli(oldestTime + 60000)).Seconds()
			return false, formatRetryAfter(retryAfter)
		}
		return false, "60"
	}

	// Add current request
	rl.redis.ZAdd(ctx, "ratelimit:"+key, redis.Z{Score: float64(now), Member: string(rune(now))})
	rl.redis.Expire(ctx, "ratelimit:"+key, 70*time.Second)

	return true, ""
}

func (l *localLimiter) allow(key string, rate, burst int) (bool, string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	bucket, ok := l.buckets[key]
	if !ok {
		bucket = &tokenBucket{
			tokens:     float64(burst),
			lastRefill: time.Now(),
			rate:       float64(rate) / 60.0, // per second
			capacity:   float64(burst),
		}
		l.buckets[key] = bucket
	}

	// Refill tokens
	now := time.Now()
	elapsed := now.Sub(bucket.lastRefill).Seconds()
	bucket.tokens = min(bucket.capacity, bucket.tokens+elapsed*bucket.rate)
	bucket.lastRefill = now

	if bucket.tokens >= 1 {
		bucket.tokens--
		return true, ""
	}

	// Calculate retry-after
	retryAfter := (1 - bucket.tokens) / bucket.rate
	return false, formatRetryAfter(retryAfter)
}

func (l *localLimiter) cleanupLoop() {
	for range l.cleanup.C {
		l.mu.Lock()
		now := time.Now()
		for k, b := range l.buckets {
			// Remove buckets not used in 10 minutes
			if now.Sub(b.lastRefill) > 10*time.Minute {
				delete(l.buckets, k)
			}
		}
		l.mu.Unlock()
	}
}

func (rl *RateLimiter) Close() {
	if rl.local != nil && rl.local.cleanup != nil {
		rl.local.cleanup.Stop()
	}
}

func parseInt64(s string) int64 {
	var n int64
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + int64(c-'0')
		}
	}
	return n
}

func formatRetryAfter(seconds float64) string {
	if seconds < 1 {
		return "1"
	}
	return string(rune(int(seconds) + 1))
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
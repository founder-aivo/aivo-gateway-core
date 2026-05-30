package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

const (
	headerRateLimitLimit     = "X-RateLimit-Limit"
	headerRateLimitRemaining = "X-RateLimit-Remaining"
	headerRateLimitReset     = "X-RateLimit-Reset"
	headerRetryAfter         = "Retry-After"
)

// RateLimiter implements sliding-window rate limiting via Upstash Redis.
// Max 3 invoice generation per IP per hour on public endpoints.
type RateLimiter struct {
	client *redis.Client
	max    int
	window time.Duration
}

// NewRateLimiter creates a rate limiter.
// max: maximum requests allowed in the window
// windowHours: time window in hours
func NewRateLimiter(client *redis.Client, max int, windowHours int) *RateLimiter {
	return &RateLimiter{
		client: client,
		max:    max,
		window: time.Duration(windowHours) * time.Hour,
	}
}

// Allow checks if a request from the given IP should be allowed.
// Returns: allowed, remaining requests, reset timestamp (unix seconds), error.
func (rl *RateLimiter) Allow(ctx context.Context, ip string, keyPrefix string) (bool, int, int64, error) {
	key := fmt.Sprintf("ratelimit:%s:%s", keyPrefix, ip)

	count, err := rl.client.Incr(ctx, key).Result()
	if err != nil {
		return false, 0, 0, fmt.Errorf("redis incr: %w", err)
	}

	// Set expiry only on first request (when count == 1)
	if count == 1 {
		rl.client.Expire(ctx, key, rl.window)
	}

	remaining := rl.max - int(count)
	if remaining < 0 {
		remaining = 0
	}

	ttl, _ := rl.client.TTL(ctx, key).Result()
	reset := time.Now().Add(ttl).Unix()

	return count <= int64(rl.max), remaining, reset, nil
}

// FiberMiddleware returns a Fiber middleware handler for rate limiting.
// Fails open — allows request if Redis is unreachable.
func (rl *RateLimiter) FiberMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ip := c.IP()
		key := "invoice"

		allowed, remaining, reset, err := rl.Allow(c.Context(), ip, key)
		if err != nil {
			slog.Warn("rate limiter redis error", "ip", ip, "error", err)
			return c.Next()
		}

		c.Set(headerRateLimitLimit, fmt.Sprintf("%d", rl.max))
		c.Set(headerRateLimitRemaining, fmt.Sprintf("%d", remaining))
		c.Set(headerRateLimitReset, fmt.Sprintf("%d", reset))

		if !allowed {
			retryAfter := reset - time.Now().Unix()
			if retryAfter < 0 {
				retryAfter = 0
			}
			c.Set(headerRetryAfter, fmt.Sprintf("%d", retryAfter))
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":               "Too Many Requests",
				"code":                "AIVO_ERR_RATE_LIMIT_EXCEEDED",
				"message":             "Anda telah mencapai ambang batas maksimal 3 pembuatan invoice per jam untuk mencegah eksploitasi sistem.",
				"retry_after_seconds": retryAfter,
			})
		}

		return c.Next()
	}
}
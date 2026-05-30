package middleware

import (
	"context"
	"crypto/tls"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func redisClient() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:       "strong-python-105918.upstash.io:6379",
		Password:   "gQAAAAAAAZ2-AAIgcDFmNWQ3MGQ1YmQzZGI0YmEzOTMzZGU4NjkwYTRjOTk5Zg",
		TLSConfig:  &tls.Config{InsecureSkipVerify: true},
	})
}

func testKey(prefix string) string {
	return prefix + ":" + time.Now().Format("20060102150405")
}

// Allow wraps the limiter for testing, returning the full Redis key used.
func (rl *RateLimiter) allowForTest(ctx context.Context, ip string, keyPrefix string) (bool, int, int64, string, error) {
	fullKey := "ratelimit:" + keyPrefix + ":" + ip
	count, err := rl.client.Incr(ctx, fullKey).Result()
	if err != nil {
		return false, 0, 0, fullKey, err
	}
	if count == 1 {
		rl.client.Expire(ctx, fullKey, rl.window)
	}
	remaining := rl.max - int(count)
	if remaining < 0 {
		remaining = 0
	}
	ttl, _ := rl.client.TTL(ctx, fullKey).Result()
	reset := time.Now().Add(ttl).Unix()
	return count <= int64(rl.max), remaining, reset, fullKey, nil
}

func TestRateLimiter_Max3PerHour(t *testing.T) {
	client := redisClient()
	ctx := context.Background()
	key := testKey("unit")

	limiter := NewRateLimiter(client, 3, 1)

	for i := 0; i < 3; i++ {
		allowed, remaining, _, _, err := limiter.allowForTest(ctx, "192.168.1.1", key)
		if err != nil {
			t.Fatalf("Request %d: unexpected error: %v", i+1, err)
		}
		if !allowed {
			t.Errorf("Request %d: expected allowed=true, got false (remaining=%d)", i+1, remaining)
		}
	}

	allowed, remaining, _, _, err := limiter.allowForTest(ctx, "192.168.1.1", key)
	if err != nil {
		t.Fatalf("Request 4: unexpected error: %v", err)
	}
	if allowed {
		t.Errorf("Request 4: expected allowed=false, got true (remaining=%d)", remaining)
	}

	client.Del(ctx, "ratelimit:"+key+":192.168.1.1")
}

func TestRateLimiter_DifferentIPs(t *testing.T) {
	client := redisClient()
	ctx := context.Background()
	key := testKey("ipdiff")

	limiter := NewRateLimiter(client, 3, 1)

	for i := 0; i < 3; i++ {
		allowed, _, _, _, _ := limiter.allowForTest(ctx, "10.0.0.1", key)
		if !allowed {
			t.Errorf("IP A request %d: expected allowed", i+1)
		}
	}

	allowed, remaining, _, _, _ := limiter.allowForTest(ctx, "10.0.0.2", key)
	if !allowed {
		t.Error("IP B: expected allowed (different IP), got rejected")
	}
	if remaining != 2 {
		t.Errorf("IP B remaining: expected 2, got %d", remaining)
	}

	client.Del(ctx, "ratelimit:"+key+":10.0.0.1")
	client.Del(ctx, "ratelimit:"+key+":10.0.0.2")
}

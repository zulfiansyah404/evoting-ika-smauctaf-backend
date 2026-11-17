package middleware

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimiterClient mendefinisikan antarmuka minimal Redis yang dibutuhkan oleh Rate Limiter
type RateLimiterClient interface {
	Incr(ctx context.Context, key string) *redis.IntCmd
	Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd
	TTL(ctx context.Context, key string) *redis.DurationCmd
}

type memoryRateEntry struct {
	count     int64
	expiresAt time.Time
}

type inMemoryRateLimiter struct {
	mu      sync.Mutex
	entries map[string]memoryRateEntry
}

func newInMemoryRateLimiter() *inMemoryRateLimiter {
	return &inMemoryRateLimiter{
		entries: make(map[string]memoryRateEntry),
	}
}

func (m *inMemoryRateLimiter) increment(key string, window time.Duration) (int64, time.Duration) {
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.entries) > 10000 {
		for k, entry := range m.entries {
			if now.After(entry.expiresAt) {
				delete(m.entries, k)
			}
		}
	}

	entry, exists := m.entries[key]
	if !exists || now.After(entry.expiresAt) {
		entry = memoryRateEntry{
			count:     1,
			expiresAt: now.Add(window),
		}
		m.entries[key] = entry
		return 1, window
	}

	entry.count++
	m.entries[key] = entry
	return entry.count, time.Until(entry.expiresAt)
}

// RateLimiter membatasi frekuensi request berdasarkan IP klien
func RateLimiter(rdb RateLimiterClient, limit int, window time.Duration, keyPrefix string) gin.HandlerFunc {
	fallback := newInMemoryRateLimiter()
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := fmt.Sprintf("ratelimit:%s:%s", keyPrefix, ip)
		checkRateLimit(c, rdb, fallback, key, limit, window)
	}
}

// RateLimiterByUser membatasi frekuensi request berdasarkan User ID (fallback ke IP jika belum ada di context)
func RateLimiterByUser(rdb RateLimiterClient, limit int, window time.Duration, keyPrefix string) gin.HandlerFunc {
	fallback := newInMemoryRateLimiter()
	return func(c *gin.Context) {
		identifier := c.GetString("user_id")
		if identifier == "" {
			identifier = c.ClientIP()
		}

		key := fmt.Sprintf("ratelimit:%s:%s", keyPrefix, identifier)
		checkRateLimit(c, rdb, fallback, key, limit, window)
	}
}

func checkRateLimit(c *gin.Context, rdb RateLimiterClient, fallback *inMemoryRateLimiter, key string, limit int, window time.Duration) {
	if rdb == nil {
		handleFallbackRateLimit(c, fallback, key, limit, window)
		return
	}

	ctx := c.Request.Context()
	count, err := rdb.Incr(ctx, key).Result()
	if err != nil {
		handleFallbackRateLimit(c, fallback, key, limit, window)
		return
	}

	if count == 1 {
		_ = rdb.Expire(ctx, key, window).Err()
	}

	if count > int64(limit) {
		ttl, _ := rdb.TTL(ctx, key).Result()
		abortRateLimited(c, ttl, window)
		return
	}

	c.Next()
}

func handleFallbackRateLimit(c *gin.Context, fallback *inMemoryRateLimiter, key string, limit int, window time.Duration) {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("RATE_LIMIT_FAIL_CLOSED")), "true") {
		c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
			"status":  "error",
			"message": "Layanan pembatasan akses sedang tidak tersedia. Silakan coba lagi nanti.",
		})
		return
	}

	count, ttl := fallback.increment(key, window)
	if count > int64(limit) {
		abortRateLimited(c, ttl, window)
		return
	}

	c.Next()
}

func abortRateLimited(c *gin.Context, ttl time.Duration, window time.Duration) {
	retryAfter := int(ttl.Seconds())
	if retryAfter <= 0 {
		retryAfter = int(window.Seconds())
	}

	c.Header("Retry-After", fmt.Sprintf("%d", retryAfter))
	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
		"status":  "error",
		"message": "Terlalu banyak permintaan. Silakan tunggu beberapa saat sebelum mencoba lagi.",
	})
}

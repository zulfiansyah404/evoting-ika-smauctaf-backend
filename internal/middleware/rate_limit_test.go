package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// mockRedisRateLimiter mengimplementasikan RateLimiterClient secara in-memory untuk unit testing
type mockRedisRateLimiter struct {
	mu      sync.Mutex
	counts  map[string]int64
	ttls    map[string]time.Duration
	failErr error
}

func newMockRedisRateLimiter() *mockRedisRateLimiter {
	return &mockRedisRateLimiter{
		counts: make(map[string]int64),
		ttls:   make(map[string]time.Duration),
	}
}

func (m *mockRedisRateLimiter) Incr(ctx context.Context, key string) *redis.IntCmd {
	cmd := redis.NewIntCmd(ctx)
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.failErr != nil {
		cmd.SetErr(m.failErr)
		return cmd
	}

	m.counts[key]++
	cmd.SetVal(m.counts[key])
	return cmd
}

func (m *mockRedisRateLimiter) Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd {
	cmd := redis.NewBoolCmd(ctx)
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.failErr != nil {
		cmd.SetErr(m.failErr)
		return cmd
	}

	m.ttls[key] = expiration
	cmd.SetVal(true)
	return cmd
}

func (m *mockRedisRateLimiter) TTL(ctx context.Context, key string) *redis.DurationCmd {
	cmd := redis.NewDurationCmd(ctx, time.Second)
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.failErr != nil {
		cmd.SetErr(m.failErr)
		return cmd
	}

	if ttl, ok := m.ttls[key]; ok {
		cmd.SetVal(ttl)
	} else {
		cmd.SetVal(60 * time.Second)
	}
	return cmd
}

func TestRateLimiter(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Requests within limit should pass", func(t *testing.T) {
		mockRDB := newMockRedisRateLimiter()
		r := gin.New()
		r.POST("/login", RateLimiter(mockRDB, 3, time.Minute, "login"), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		for i := 1; i <= 3; i++ {
			req := httptest.NewRequest(http.MethodPost, "/login", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("request #%d expected 200, got %d", i, w.Code)
			}
		}
	})

	t.Run("Requests exceeding limit should return 429 Too Many Requests", func(t *testing.T) {
		mockRDB := newMockRedisRateLimiter()
		r := gin.New()
		r.POST("/login", RateLimiter(mockRDB, 2, time.Minute, "login"), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		// 1st request -> OK
		req1 := httptest.NewRequest(http.MethodPost, "/login", nil)
		w1 := httptest.NewRecorder()
		r.ServeHTTP(w1, req1)
		if w1.Code != http.StatusOK {
			t.Fatalf("request #1 expected 200, got %d", w1.Code)
		}

		// 2nd request -> OK
		req2 := httptest.NewRequest(http.MethodPost, "/login", nil)
		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, req2)
		if w2.Code != http.StatusOK {
			t.Fatalf("request #2 expected 200, got %d", w2.Code)
		}

		// 3rd request -> 429 Too Many Requests
		req3 := httptest.NewRequest(http.MethodPost, "/login", nil)
		w3 := httptest.NewRecorder()
		r.ServeHTTP(w3, req3)
		if w3.Code != http.StatusTooManyRequests {
			t.Fatalf("request #3 expected 429, got %d", w3.Code)
		}

		// Ensure Retry-After header is present
		if retryAfter := w3.Header().Get("Retry-After"); retryAfter == "" {
			t.Errorf("expected Retry-After header on 429 response, got empty")
		}
	})

	t.Run("RateLimiterByUser throttles based on user_id context", func(t *testing.T) {
		mockRDB := newMockRedisRateLimiter()
		r := gin.New()
		r.POST("/ballots", func(c *gin.Context) {
			c.Set("user_id", "voter-user-123")
			c.Next()
		}, RateLimiterByUser(mockRDB, 2, time.Minute, "ballot"), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		for i := 1; i <= 2; i++ {
			req := httptest.NewRequest(http.MethodPost, "/ballots", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("request #%d expected 200, got %d", i, w.Code)
			}
		}

		// 3rd request from same user -> 429
		req3 := httptest.NewRequest(http.MethodPost, "/ballots", nil)
		w3 := httptest.NewRecorder()
		r.ServeHTTP(w3, req3)
		if w3.Code != http.StatusTooManyRequests {
			t.Fatalf("request #3 expected 429 for same user, got %d", w3.Code)
		}
	})

	t.Run("Nil Redis client should use in-memory fallback limiter", func(t *testing.T) {
		r := gin.New()
		r.POST("/login", RateLimiter(nil, 2, time.Minute, "login"), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		for i := 1; i <= 2; i++ {
			req := httptest.NewRequest(http.MethodPost, "/login", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("nil redis request #%d expected 200 OK, got %d", i, w.Code)
			}
		}

		req3 := httptest.NewRequest(http.MethodPost, "/login", nil)
		w3 := httptest.NewRecorder()
		r.ServeHTTP(w3, req3)
		if w3.Code != http.StatusTooManyRequests {
			t.Fatalf("nil redis request #3 expected 429 Too Many Requests, got %d", w3.Code)
		}
	})

	t.Run("Redis error should use in-memory fallback limiter", func(t *testing.T) {
		mockRDB := newMockRedisRateLimiter()
		mockRDB.failErr = errors.New("connection reset by peer")

		r := gin.New()
		r.POST("/login", RateLimiter(mockRDB, 2, time.Minute, "login"), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		for i := 1; i <= 2; i++ {
			req := httptest.NewRequest(http.MethodPost, "/login", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("redis error request #%d expected 200 OK, got %d", i, w.Code)
			}
		}

		req3 := httptest.NewRequest(http.MethodPost, "/login", nil)
		w3 := httptest.NewRecorder()
		r.ServeHTTP(w3, req3)
		if w3.Code != http.StatusTooManyRequests {
			t.Fatalf("redis error request #3 expected 429 Too Many Requests, got %d", w3.Code)
		}
	})

	t.Run("RATE_LIMIT_FAIL_CLOSED=true returns 503 on Redis error", func(t *testing.T) {
		os.Setenv("RATE_LIMIT_FAIL_CLOSED", "true")
		defer os.Unsetenv("RATE_LIMIT_FAIL_CLOSED")

		mockRDB := newMockRedisRateLimiter()
		mockRDB.failErr = errors.New("redis down")

		r := gin.New()
		r.POST("/login", RateLimiter(mockRDB, 2, time.Minute, "login"), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("expected 503 Service Unavailable, got %d", w.Code)
		}
	})

	t.Run("Spoofed X-Forwarded-For is ignored when trusted proxies is nil", func(t *testing.T) {
		mockRDB := newMockRedisRateLimiter()
		r := gin.New()
		if err := r.SetTrustedProxies(nil); err != nil {
			t.Fatalf("SetTrustedProxies(nil) failed: %v", err)
		}
		r.POST("/login", RateLimiter(mockRDB, 1, time.Minute, "login"), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		req1 := httptest.NewRequest(http.MethodPost, "/login", nil)
		req1.RemoteAddr = "203.0.113.10:1234"
		req1.Header.Set("X-Forwarded-For", "1.1.1.1")
		w1 := httptest.NewRecorder()
		r.ServeHTTP(w1, req1)
		if w1.Code != http.StatusOK {
			t.Fatalf("request #1 expected 200, got %d", w1.Code)
		}

		req2 := httptest.NewRequest(http.MethodPost, "/login", nil)
		req2.RemoteAddr = "203.0.113.10:1235"
		req2.Header.Set("X-Forwarded-For", "2.2.2.2")
		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, req2)
		if w2.Code != http.StatusTooManyRequests {
			t.Fatalf("request #2 with spoofed X-Forwarded-For expected 429, got %d", w2.Code)
		}
	})
}

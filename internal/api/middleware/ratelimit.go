package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"github.com/sabyabhoi/backend-template/internal/config"
	"github.com/sabyabhoi/backend-template/pkg/response"
)

// RateLimitMiddleware provides rate limiting middleware
type RateLimitMiddleware struct {
	rps       float64
	burst     int
	limiters  map[string]*rate.Limiter
	mu        sync.RWMutex
	cleanupMu sync.Mutex
}

// NewRateLimitMiddleware creates a new RateLimitMiddleware
func NewRateLimitMiddleware(cfg *config.RateLimitConfig) *RateLimitMiddleware {
	m := &RateLimitMiddleware{
		rps:      cfg.RequestsPerSecond,
		burst:    cfg.Burst,
		limiters: make(map[string]*rate.Limiter),
	}

	// Start cleanup goroutine to remove old limiters
	go m.cleanupRoutine()

	return m
}

// Handler returns the rate limiting middleware handler
func (m *RateLimitMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		limiter := m.getLimiter(clientIP)

		if !limiter.Allow() {
			response.TooManyRequests(c)
			c.Abort()
			return
		}

		c.Next()
	}
}

// getLimiter returns or creates a rate limiter for the given key
func (m *RateLimitMiddleware) getLimiter(key string) *rate.Limiter {
	m.mu.RLock()
	limiter, exists := m.limiters[key]
	m.mu.RUnlock()

	if exists {
		return limiter
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// Double-check after acquiring write lock
	limiter, exists = m.limiters[key]
	if exists {
		return limiter
	}

	limiter = rate.NewLimiter(rate.Limit(m.rps), m.burst)
	m.limiters[key] = limiter

	return limiter
}

// cleanupRoutine periodically cleans up old limiters to prevent memory leaks
func (m *RateLimitMiddleware) cleanupRoutine() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		m.cleanup()
	}
}

// cleanup removes limiters that haven't been used recently
func (m *RateLimitMiddleware) cleanup() {
	m.cleanupMu.Lock()
	defer m.cleanupMu.Unlock()

	m.mu.Lock()
	defer m.mu.Unlock()

	// Simple cleanup: if we have too many limiters, clear them all
	// In production, you might want to track last access time
	if len(m.limiters) > 10000 {
		m.limiters = make(map[string]*rate.Limiter)
	}
}

// SkipRateLimit returns a middleware that skips rate limiting for certain paths
func SkipRateLimit(paths ...string) gin.HandlerFunc {
	pathMap := make(map[string]bool)
	for _, p := range paths {
		pathMap[p] = true
	}

	return func(c *gin.Context) {
		if pathMap[c.FullPath()] {
			c.Set("skip_rate_limit", true)
		}
		c.Next()
	}
}

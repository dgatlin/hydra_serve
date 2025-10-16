package middleware

import (
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/hydraserve/services/gateway/internal/config"
)

// RateLimitMiddleware implements rate limiting
func RateLimitMiddleware(cfg config.RateLimitConfig) func(http.Handler) http.Handler {
	limiter := newRateLimiter(cfg)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get client identifier (IP or user ID from context)
			clientID := r.RemoteAddr
			if userID, ok := r.Context().Value(userIDKey).(string); ok {
				clientID = userID
			}

			if !limiter.Allow(clientID) {
				http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

type rateLimiter struct {
	limiters map[string]*rate.Limiter
	mu       sync.RWMutex
	rate     rate.Limit
	burst    int
}

func newRateLimiter(cfg config.RateLimitConfig) *rateLimiter {
	rl := &rateLimiter{
		limiters: make(map[string]*rate.Limiter),
		rate:     0, // Will be set to 0 if disabled
		burst:    0,
	}

	// Only set rate limiting if enabled
	if cfg.Enabled {
		r := rate.Limit(float64(cfg.RequestsPerMin) / 60.0) // Convert to per-second rate
		rl.rate = r
		rl.burst = cfg.BurstSize
		
		// Cleanup old limiters periodically
		go rl.cleanupWorker()
	}

	return rl
}

func (rl *rateLimiter) Allow(clientID string) bool {
	// If rate limiting is disabled (rate = 0), always allow
	if rl.rate == 0 {
		return true
	}

	rl.mu.Lock()
	limiter, exists := rl.limiters[clientID]
	if !exists {
		limiter = rate.NewLimiter(rl.rate, rl.burst)
		rl.limiters[clientID] = limiter
	}
	rl.mu.Unlock()

	return limiter.Allow()
}

func (rl *rateLimiter) cleanupWorker() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		// Simple cleanup: remove limiters not used recently
		// In production, implement proper LRU cache
		if len(rl.limiters) > 10000 {
			rl.limiters = make(map[string]*rate.Limiter)
		}
		rl.mu.Unlock()
	}
}


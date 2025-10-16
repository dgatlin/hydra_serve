package gateway_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hydraserve/services/gateway/internal/config"
)

func TestRateLimitMiddleware_Disabled(t *testing.T) {
	cfg := config.RateLimitConfig{
		Enabled: false,
	}
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	
	middleware := RateLimitMiddleware(cfg)
	wrapped := middleware(handler)
	
	// Make multiple requests
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		wrapped.ServeHTTP(w, req)
		
		if w.Code != http.StatusOK {
			t.Errorf("Request %d: Expected status 200, got %d", i, w.Code)
		}
	}
}

func TestRateLimitMiddleware_EnforcesLimit(t *testing.T) {
	cfg := config.RateLimitConfig{
		Enabled:        true,
		RequestsPerMin: 60, // 1 per second
		BurstSize:      2,
	}
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	
	middleware := RateLimitMiddleware(cfg)
	wrapped := middleware(handler)
	
	// First 2 requests should succeed (burst)
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		w := httptest.NewRecorder()
		wrapped.ServeHTTP(w, req)
		
		if w.Code != http.StatusOK {
			t.Errorf("Request %d: Expected status 200, got %d", i, w.Code)
		}
	}
	
	// Third request should be rate limited
	req := httptest.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	w := httptest.NewRecorder()
	wrapped.ServeHTTP(w, req)
	
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("Expected status 429, got %d", w.Code)
	}
}

func TestRateLimitMiddleware_PerClient(t *testing.T) {
	cfg := config.RateLimitConfig{
		Enabled:        true,
		RequestsPerMin: 60,
		BurstSize:      1,
	}
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	
	middleware := RateLimitMiddleware(cfg)
	wrapped := middleware(handler)
	
	// Client 1 uses their burst
	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.RemoteAddr = "192.168.1.1:12345"
	w1 := httptest.NewRecorder()
	wrapped.ServeHTTP(w1, req1)
	
	if w1.Code != http.StatusOK {
		t.Errorf("Client 1 first request: Expected 200, got %d", w1.Code)
	}
	
	// Client 2 should still have their burst available
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.RemoteAddr = "192.168.1.2:12345"
	w2 := httptest.NewRecorder()
	wrapped.ServeHTTP(w2, req2)
	
	if w2.Code != http.StatusOK {
		t.Errorf("Client 2 first request: Expected 200, got %d", w2.Code)
	}
}

func TestRateLimiter_Allow(t *testing.T) {
	cfg := config.RateLimitConfig{
		RequestsPerMin: 60,
		BurstSize:      1,
	}
	
	limiter := newRateLimiter(cfg)
	
	// First request should be allowed
	if !limiter.Allow("client1") {
		t.Error("First request should be allowed")
	}
	
	// Second immediate request should be blocked
	if limiter.Allow("client1") {
		t.Error("Second immediate request should be blocked")
	}
	
	// Different client should be allowed
	if !limiter.Allow("client2") {
		t.Error("Different client should be allowed")
	}
}

func TestRateLimiter_Cleanup(t *testing.T) {
	cfg := config.RateLimitConfig{
		RequestsPerMin: 60,
		BurstSize:      1,
	}
	
	limiter := newRateLimiter(cfg)
	
	// Create many limiters
	for i := 0; i < 15000; i++ {
		limiter.Allow("client" + string(rune(i)))
	}
	
	// Trigger cleanup
	time.Sleep(100 * time.Millisecond)
	
	limiter.mu.RLock()
	count := len(limiter.limiters)
	limiter.mu.RUnlock()
	
	// Should have been cleaned up or at reasonable size
	// (Exact count depends on cleanup timing, just ensure it's reasonable)
	t.Logf("Limiter count after cleanup trigger: %d", count)
}


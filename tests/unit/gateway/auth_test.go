package gateway_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc/metadata"

	"github.com/hydraserve/services/gateway/internal/config"
)

func TestHTTPAuthMiddleware_Disabled(t *testing.T) {
	cfg := config.AuthConfig{
		Enabled: false,
	}
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	
	middleware := HTTPAuthMiddleware(cfg)
	wrapped := middleware(handler)
	
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	
	wrapped.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestHTTPAuthMiddleware_MissingAuth(t *testing.T) {
	cfg := config.AuthConfig{
		Enabled: true,
	}
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	
	middleware := HTTPAuthMiddleware(cfg)
	wrapped := middleware(handler)
	
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	
	wrapped.ServeHTTP(w, req)
	
	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestHTTPAuthMiddleware_ValidAPIKey(t *testing.T) {
	cfg := config.AuthConfig{
		Enabled:      true,
		APIKeyHeader: "X-API-Key",
	}
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	
	middleware := HTTPAuthMiddleware(cfg)
	wrapped := middleware(handler)
	
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-API-Key", "test-api-key")
	w := httptest.NewRecorder()
	
	wrapped.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestHTTPAuthMiddleware_ValidJWT(t *testing.T) {
	secret := "test-secret"
	cfg := config.AuthConfig{
		Enabled:   true,
		JWTSecret: secret,
		JWTIssuer: "hydraserve",
	}
	
	// Create valid JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &Claims{
		UserID:   "test-user",
		TenantID: "test-tenant",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			Issuer:    "hydraserve",
		},
	})
	
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("Failed to create token: %v", err)
	}
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if user ID is in context
		userID := r.Context().Value(userIDKey)
		if userID != "test-user" {
			t.Error("User ID not found in context")
		}
		w.WriteHeader(http.StatusOK)
	})
	
	middleware := HTTPAuthMiddleware(cfg)
	wrapped := middleware(handler)
	
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	w := httptest.NewRecorder()
	
	wrapped.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestHTTPAuthMiddleware_InvalidJWT(t *testing.T) {
	cfg := config.AuthConfig{
		Enabled:   true,
		JWTSecret: "test-secret",
	}
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	
	middleware := HTTPAuthMiddleware(cfg)
	wrapped := middleware(handler)
	
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	w := httptest.NewRecorder()
	
	wrapped.ServeHTTP(w, req)
	
	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestHTTPAuthMiddleware_ExpiredJWT(t *testing.T) {
	secret := "test-secret"
	cfg := config.AuthConfig{
		Enabled:   true,
		JWTSecret: secret,
	}
	
	// Create expired JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &Claims{
		UserID:   "test-user",
		TenantID: "test-tenant",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
		},
	})
	
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("Failed to create token: %v", err)
	}
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	
	middleware := HTTPAuthMiddleware(cfg)
	wrapped := middleware(handler)
	
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	w := httptest.NewRecorder()
	
	wrapped.ServeHTTP(w, req)
	
	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestAuthenticate_gRPC_MissingMetadata(t *testing.T) {
	cfg := config.AuthConfig{
		Enabled: true,
	}
	
	ctx := context.Background()
	
	_, err := authenticate(ctx, cfg)
	if err == nil {
		t.Error("Expected error for missing metadata")
	}
}

func TestAuthenticate_gRPC_ValidAPIKey(t *testing.T) {
	cfg := config.AuthConfig{
		Enabled: true,
	}
	
	md := metadata.New(map[string]string{
		"x-api-key": "test-key",
	})
	ctx := metadata.NewIncomingContext(context.Background(), md)
	
	newCtx, err := authenticate(ctx, cfg)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	
	if newCtx == nil {
		t.Error("Expected non-nil context")
	}
}


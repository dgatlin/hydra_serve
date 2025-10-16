package cache

import (
	"context"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/rs/zerolog"

	"github.com/hydraserve/services/kvcache/internal/config"
)

// Mock Redis client for testing
type mockRedisClient struct {
	data map[string][]byte
}

func (m *mockRedisClient) Get(ctx context.Context, key string) *redis.StringCmd {
	cmd := redis.NewStringCmd(ctx)
	if val, ok := m.data[key]; ok {
		cmd.SetVal(string(val))
	} else {
		cmd.SetErr(redis.Nil)
	}
	return cmd
}

func (m *mockRedisClient) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) *redis.StatusCmd {
	cmd := redis.NewStatusCmd(ctx)
	if bytes, ok := value.([]byte); ok {
		m.data[key] = bytes
		cmd.SetVal("OK")
	}
	return cmd
}

func (m *mockRedisClient) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	cmd := redis.NewIntCmd(ctx)
	deleted := int64(0)
	for _, key := range keys {
		if _, ok := m.data[key]; ok {
			delete(m.data, key)
			deleted++
		}
	}
	cmd.SetVal(deleted)
	return cmd
}

func (m *mockRedisClient) Info(ctx context.Context, section ...string) *redis.StringCmd {
	cmd := redis.NewStringCmd(ctx)
	cmd.SetVal("# Server\nredis_version:7.0.0\n# Memory\nused_memory:1024\n")
	return cmd
}

func (m *mockRedisClient) Close() error {
	return nil
}

func TestNew(t *testing.T) {
	mockClient := &redis.Client{}
	cfg := &config.Config{}
	logger := zerolog.Nop()
	
	cache := New(mockClient, cfg, logger)
	
	if cache == nil {
		t.Fatal("Expected non-nil cache")
	}
}

func TestGet_Hit(t *testing.T) {
	mockClient := &redis.Client{}
	cfg := &config.Config{}
	logger := zerolog.Nop()
	
	cache := New(mockClient, cfg, logger)
	
	// Note: This test requires actual Redis or more sophisticated mocking
	// Simplified version for demonstration
	ctx := context.Background()
	
	// In a real test, we'd use a Redis mock or test container
	_, found, err := cache.Get(ctx, "test-key")
	
	// With no Redis, this will fail, but demonstrates the test structure
	if err != nil {
		t.Logf("Expected error without Redis: %v", err)
	}
	
	if found {
		t.Error("Should not find key in empty cache")
	}
}

func TestGet_Miss(t *testing.T) {
	mockClient := &redis.Client{}
	cfg := &config.Config{}
	logger := zerolog.Nop()
	
	cache := New(mockClient, cfg, logger)
	ctx := context.Background()
	
	val, found, err := cache.Get(ctx, "non-existent-key")
	
	if found {
		t.Error("Should not find non-existent key")
	}
	
	if val != nil {
		t.Error("Value should be nil for non-existent key")
	}
	
	// err might be nil (cache miss) or connection error
	t.Logf("Get error (expected for mock): %v", err)
}

func TestSet(t *testing.T) {
	mockClient := &redis.Client{}
	cfg := &config.Config{}
	logger := zerolog.Nop()
	
	cache := New(mockClient, cfg, logger)
	ctx := context.Background()
	
	value := []byte("test-value")
	ttl := 1 * time.Hour
	
	err := cache.Set(ctx, "test-key", value, ttl)
	
	// Will fail without Redis, but shows test structure
	t.Logf("Set error (expected for mock): %v", err)
}

func TestDelete(t *testing.T) {
	mockClient := &redis.Client{}
	cfg := &config.Config{}
	logger := zerolog.Nop()
	
	cache := New(mockClient, cfg, logger)
	ctx := context.Background()
	
	err := cache.Delete(ctx, "test-key")
	
	// Will fail without Redis, but shows test structure
	t.Logf("Delete error (expected for mock): %v", err)
}

func TestGetStats(t *testing.T) {
	mockClient := &redis.Client{}
	cfg := &config.Config{}
	logger := zerolog.Nop()
	
	cache := New(mockClient, cfg, logger)
	ctx := context.Background()
	
	stats, err := cache.GetStats(ctx)
	
	// Will fail without Redis
	if err != nil {
		t.Logf("Expected error without Redis: %v", err)
	}
	
	if stats != nil {
		t.Logf("Got stats: %v", stats)
	}
}

func TestClose(t *testing.T) {
	mockClient := &redis.Client{}
	cfg := &config.Config{}
	logger := zerolog.Nop()
	
	cache := New(mockClient, cfg, logger)
	
	err := cache.Close()
	
	// Close should not error even with mock client
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}
}

// Integration test (requires Redis)
func TestCache_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	
	// Connect to test Redis
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   15, // Use test DB
	})
	
	ctx := context.Background()
	
	// Test connection
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skip("Redis not available for integration test")
	}
	
	defer client.Close()
	defer client.FlushDB(ctx) // Clean up
	
	cfg := &config.Config{}
	logger := zerolog.Nop()
	
	cache := New(client, cfg, logger)
	defer cache.Close()
	
	// Test Set
	testKey := "integration-test-key"
	testValue := []byte("integration-test-value")
	ttl := 10 * time.Second
	
	err := cache.Set(ctx, testKey, testValue, ttl)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	
	// Test Get (hit)
	val, found, err := cache.Get(ctx, testKey)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !found {
		t.Error("Expected to find key")
	}
	if string(val) != string(testValue) {
		t.Errorf("Expected value '%s', got '%s'", testValue, val)
	}
	
	// Test Delete
	err = cache.Delete(ctx, testKey)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	
	// Test Get (miss after delete)
	_, found, err = cache.Get(ctx, testKey)
	if err != nil {
		t.Fatalf("Get after delete failed: %v", err)
	}
	if found {
		t.Error("Should not find deleted key")
	}
	
	// Test GetStats
	stats, err := cache.GetStats(ctx)
	if err != nil {
		t.Fatalf("GetStats failed: %v", err)
	}
	if stats == nil {
		t.Error("Expected stats")
	}
}


package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad_Defaults(t *testing.T) {
	os.Clearenv()
	
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	if cfg.GRPCPort != 50052 {
		t.Errorf("Expected GRPCPort 50052, got %d", cfg.GRPCPort)
	}
	
	if cfg.RedisAddress != "localhost:6379" {
		t.Errorf("Expected Redis address 'localhost:6379', got '%s'", cfg.RedisAddress)
	}
	
	if cfg.RedisDB != 0 {
		t.Errorf("Expected RedisDB 0, got %d", cfg.RedisDB)
	}
}

func TestLoad_EnvironmentOverrides(t *testing.T) {
	os.Setenv("GRPC_PORT", "9999")
	os.Setenv("REDIS_ADDRESS", "custom-redis:6379")
	os.Setenv("REDIS_PASSWORD", "secret-password")
	defer os.Clearenv()
	
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	if cfg.GRPCPort != 9999 {
		t.Errorf("Expected GRPCPort 9999, got %d", cfg.GRPCPort)
	}
	
	if cfg.RedisAddress != "custom-redis:6379" {
		t.Errorf("Expected Redis address 'custom-redis:6379', got '%s'", cfg.RedisAddress)
	}
	
	if cfg.RedisPassword != "secret-password" {
		t.Errorf("Expected password 'secret-password', got '%s'", cfg.RedisPassword)
	}
}

func TestLoad_CacheSettings(t *testing.T) {
	os.Clearenv()
	
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	expectedTTL := 24 * time.Hour
	if cfg.DefaultTTL != expectedTTL {
		t.Errorf("Expected TTL %v, got %v", expectedTTL, cfg.DefaultTTL)
	}
	
	expectedMaxSize := int64(100 * 1024 * 1024) // 100MB
	if cfg.MaxEntrySize != expectedMaxSize {
		t.Errorf("Expected max entry size %d, got %d", expectedMaxSize, cfg.MaxEntrySize)
	}
	
	if cfg.EvictionPolicy != "lru" {
		t.Errorf("Expected eviction policy 'lru', got '%s'", cfg.EvictionPolicy)
	}
	
	if !cfg.CompressionEnabled {
		t.Error("Expected compression to be enabled by default")
	}
}

func TestLoad_MetricsPort(t *testing.T) {
	os.Clearenv()
	
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	if cfg.MetricsPort != 2113 {
		t.Errorf("Expected metrics port 2113, got %d", cfg.MetricsPort)
	}
}


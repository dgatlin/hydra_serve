package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	GRPCPort int
	
	// Redis
	RedisAddress  string
	RedisPassword string
	RedisDB       int
	
	// Cache settings
	DefaultTTL       time.Duration
	MaxEntrySize     int64
	EvictionPolicy   string
	CompressionEnabled bool
	
	// Metrics
	MetricsPort int
}

func Load() (*Config, error) {
	cfg := &Config{
		GRPCPort:           50052,
		RedisAddress:       "localhost:6379",
		RedisDB:            0,
		DefaultTTL:         24 * time.Hour,
		MaxEntrySize:       100 * 1024 * 1024, // 100MB
		EvictionPolicy:     "lru",
		CompressionEnabled: true,
		MetricsPort:        2113,
	}

	if port := os.Getenv("GRPC_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.GRPCPort = p
		}
	}

	if addr := os.Getenv("REDIS_ADDRESS"); addr != "" {
		cfg.RedisAddress = addr
	}

	if pass := os.Getenv("REDIS_PASSWORD"); pass != "" {
		cfg.RedisPassword = pass
	}

	return cfg, nil
}


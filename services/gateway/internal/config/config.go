package config

import (
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds the gateway configuration
type Config struct {
	HTTPPort int    `yaml:"http_port"`
	GRPCPort int    `yaml:"grpc_port"`
	LogLevel string `yaml:"log_level"`

	Scheduler SchedulerConfig `yaml:"scheduler"`
	Auth      AuthConfig      `yaml:"auth"`
	RateLimit RateLimitConfig `yaml:"rate_limit"`
	Telemetry TelemetryConfig `yaml:"telemetry"`
}

// SchedulerConfig configures the scheduler client
type SchedulerConfig struct {
	Address string        `yaml:"address"`
	Timeout time.Duration `yaml:"timeout"`
}

// AuthConfig configures authentication
type AuthConfig struct {
	Enabled       bool   `yaml:"enabled"`
	JWTSecret     string `yaml:"jwt_secret"`
	JWTIssuer     string `yaml:"jwt_issuer"`
	APIKeyHeader  string `yaml:"api_key_header"`
	AllowInsecure bool   `yaml:"allow_insecure"`
}

// RateLimitConfig configures rate limiting
type RateLimitConfig struct {
	Enabled          bool    `yaml:"enabled"`
	RequestsPerMin   int     `yaml:"requests_per_minute"`
	BurstSize        int     `yaml:"burst_size"`
	TokensPerRequest float64 `yaml:"tokens_per_request"`
}

// TelemetryConfig configures OpenTelemetry
type TelemetryConfig struct {
	Enabled       bool   `yaml:"enabled"`
	OTLPEndpoint  string `yaml:"otlp_endpoint"`
	ServiceName   string `yaml:"service_name"`
	SampleRate    float64 `yaml:"sample_rate"`
	MetricsPort   int    `yaml:"metrics_port"`
}

// Load loads configuration from file and environment variables
func Load() (*Config, error) {
	cfg := &Config{
		HTTPPort: 8080,
		GRPCPort: 9090,
		LogLevel: "info",
		Scheduler: SchedulerConfig{
			Address: "scheduler:50051",
			Timeout: 30 * time.Second,
		},
		Auth: AuthConfig{
			Enabled:       true,
			JWTSecret:     "",
			JWTIssuer:     "hydraserve",
			APIKeyHeader:  "X-API-Key",
			AllowInsecure: false,
		},
		RateLimit: RateLimitConfig{
			Enabled:          true,
			RequestsPerMin:   100,
			BurstSize:        20,
			TokensPerRequest: 1.0,
		},
		Telemetry: TelemetryConfig{
			Enabled:      true,
			OTLPEndpoint: "otel-collector:4317",
			ServiceName:  "hydraserve-gateway",
			SampleRate:   1.0,
			MetricsPort:  2112,
		},
	}

	// Load from file if exists
	if configFile := os.Getenv("CONFIG_FILE"); configFile != "" {
		data, err := os.ReadFile(configFile)
		if err == nil {
			if err := yaml.Unmarshal(data, cfg); err != nil {
				return nil, err
			}
		}
	}

	// Override with environment variables
	if port := os.Getenv("HTTP_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.HTTPPort = p
		}
	}

	if port := os.Getenv("GRPC_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.GRPCPort = p
		}
	}

	if addr := os.Getenv("SCHEDULER_ADDRESS"); addr != "" {
		cfg.Scheduler.Address = addr
	}

	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		cfg.Auth.JWTSecret = secret
	}

	if endpoint := os.Getenv("OTLP_ENDPOINT"); endpoint != "" {
		cfg.Telemetry.OTLPEndpoint = endpoint
	}

	return cfg, nil
}


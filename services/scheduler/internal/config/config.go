package config

import (
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds the scheduler configuration
type Config struct {
	GRPCPort  int    `yaml:"grpc_port"`
	LogLevel  string `yaml:"log_level"`
	
	Scheduling SchedulingConfig `yaml:"scheduling"`
	Batching   BatchingConfig   `yaml:"batching"`
	Telemetry  TelemetryConfig  `yaml:"telemetry"`
}

// SchedulingConfig configures scheduling behavior
type SchedulingConfig struct {
	Strategy              string        `yaml:"strategy"` // round_robin, least_loaded, affinity
	PreferCachedModel     bool          `yaml:"prefer_cached_model"`
	NodeHealthCheckPeriod time.Duration `yaml:"node_health_check_period"`
	NodeTimeout           time.Duration `yaml:"node_timeout"`
}

// BatchingConfig configures micro-batching
type BatchingConfig struct {
	Enabled        bool          `yaml:"enabled"`
	MaxBatchSize   int           `yaml:"max_batch_size"`
	BatchTimeout   time.Duration `yaml:"batch_timeout"`
	MinBatchSize   int           `yaml:"min_batch_size"`
}

// TelemetryConfig configures OpenTelemetry
type TelemetryConfig struct {
	Enabled      bool    `yaml:"enabled"`
	OTLPEndpoint string  `yaml:"otlp_endpoint"`
	ServiceName  string  `yaml:"service_name"`
	SampleRate   float64 `yaml:"sample_rate"`
	MetricsPort  int     `yaml:"metrics_port"`
}

// Load loads configuration from file and environment variables
func Load() (*Config, error) {
	cfg := &Config{
		GRPCPort: 50051,
		LogLevel: "info",
		Scheduling: SchedulingConfig{
			Strategy:              "least_loaded",
			PreferCachedModel:     true,
			NodeHealthCheckPeriod: 30 * time.Second,
			NodeTimeout:           60 * time.Second,
		},
		Batching: BatchingConfig{
			Enabled:      true,
			MaxBatchSize: 32,
			BatchTimeout: 100 * time.Millisecond,
			MinBatchSize: 1,
		},
		Telemetry: TelemetryConfig{
			Enabled:      true,
			OTLPEndpoint: "otel-collector:4317",
			ServiceName:  "hydraserve-scheduler",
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
	if port := os.Getenv("GRPC_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.GRPCPort = p
		}
	}

	if strategy := os.Getenv("SCHEDULING_STRATEGY"); strategy != "" {
		cfg.Scheduling.Strategy = strategy
	}

	if endpoint := os.Getenv("OTLP_ENDPOINT"); endpoint != "" {
		cfg.Telemetry.OTLPEndpoint = endpoint
	}

	return cfg, nil
}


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
	
	if cfg.GRPCPort != 50051 {
		t.Errorf("Expected GRPCPort 50051, got %d", cfg.GRPCPort)
	}
	
	if cfg.Scheduling.Strategy != "least_loaded" {
		t.Errorf("Expected strategy 'least_loaded', got '%s'", cfg.Scheduling.Strategy)
	}
	
	if !cfg.Scheduling.PreferCachedModel {
		t.Error("Expected PreferCachedModel to be true by default")
	}
}

func TestLoad_EnvironmentOverrides(t *testing.T) {
	os.Setenv("GRPC_PORT", "9999")
	os.Setenv("SCHEDULING_STRATEGY", "round_robin")
	defer os.Clearenv()
	
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	if cfg.GRPCPort != 9999 {
		t.Errorf("Expected GRPCPort 9999, got %d", cfg.GRPCPort)
	}
	
	if cfg.Scheduling.Strategy != "round_robin" {
		t.Errorf("Expected strategy 'round_robin', got '%s'", cfg.Scheduling.Strategy)
	}
}

func TestLoad_BatchingConfig(t *testing.T) {
	os.Clearenv()
	
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	if !cfg.Batching.Enabled {
		t.Error("Expected batching to be enabled by default")
	}
	
	if cfg.Batching.MaxBatchSize != 32 {
		t.Errorf("Expected max batch size 32, got %d", cfg.Batching.MaxBatchSize)
	}
	
	expectedTimeout := 100 * time.Millisecond
	if cfg.Batching.BatchTimeout != expectedTimeout {
		t.Errorf("Expected batch timeout %v, got %v", expectedTimeout, cfg.Batching.BatchTimeout)
	}
}

func TestLoad_TelemetryConfig(t *testing.T) {
	os.Clearenv()
	
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	if !cfg.Telemetry.Enabled {
		t.Error("Expected telemetry to be enabled by default")
	}
	
	if cfg.Telemetry.ServiceName != "hydraserve-scheduler" {
		t.Errorf("Expected service name 'hydraserve-scheduler', got '%s'", cfg.Telemetry.ServiceName)
	}
}

func TestLoad_SchedulingTimeouts(t *testing.T) {
	os.Clearenv()
	
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	expectedHealthCheck := 30 * time.Second
	if cfg.Scheduling.NodeHealthCheckPeriod != expectedHealthCheck {
		t.Errorf("Expected health check period %v, got %v", expectedHealthCheck, cfg.Scheduling.NodeHealthCheckPeriod)
	}
	
	expectedTimeout := 60 * time.Second
	if cfg.Scheduling.NodeTimeout != expectedTimeout {
		t.Errorf("Expected node timeout %v, got %v", expectedTimeout, cfg.Scheduling.NodeTimeout)
	}
}


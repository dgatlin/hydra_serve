package gateway_test

import (
	"os"
	"testing"
	"time"
)

func TestLoad_Defaults(t *testing.T) {
	// Clear env vars
	os.Clearenv()
	
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	if cfg.HTTPPort != 8080 {
		t.Errorf("Expected HTTPPort 8080, got %d", cfg.HTTPPort)
	}
	
	if cfg.GRPCPort != 9090 {
		t.Errorf("Expected GRPCPort 9090, got %d", cfg.GRPCPort)
	}
	
	if cfg.Scheduler.Address != "scheduler:50051" {
		t.Errorf("Expected scheduler address 'scheduler:50051', got '%s'", cfg.Scheduler.Address)
	}
}

func TestLoad_EnvironmentOverrides(t *testing.T) {
	os.Setenv("HTTP_PORT", "9999")
	os.Setenv("GRPC_PORT", "8888")
	os.Setenv("SCHEDULER_ADDRESS", "custom-scheduler:50051")
	defer os.Clearenv()
	
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	if cfg.HTTPPort != 9999 {
		t.Errorf("Expected HTTPPort 9999, got %d", cfg.HTTPPort)
	}
	
	if cfg.GRPCPort != 8888 {
		t.Errorf("Expected GRPCPort 8888, got %d", cfg.GRPCPort)
	}
	
	if cfg.Scheduler.Address != "custom-scheduler:50051" {
		t.Errorf("Expected scheduler address 'custom-scheduler:50051', got '%s'", cfg.Scheduler.Address)
	}
}

func TestLoad_RateLimitDefaults(t *testing.T) {
	os.Clearenv()
	
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	if !cfg.RateLimit.Enabled {
		t.Error("Expected rate limiting to be enabled by default")
	}
	
	if cfg.RateLimit.RequestsPerMin != 100 {
		t.Errorf("Expected 100 requests per minute, got %d", cfg.RateLimit.RequestsPerMin)
	}
	
	if cfg.RateLimit.BurstSize != 20 {
		t.Errorf("Expected burst size 20, got %d", cfg.RateLimit.BurstSize)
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
	
	if cfg.Telemetry.ServiceName != "hydraserve-gateway" {
		t.Errorf("Expected service name 'hydraserve-gateway', got '%s'", cfg.Telemetry.ServiceName)
	}
	
	if cfg.Telemetry.SampleRate != 1.0 {
		t.Errorf("Expected sample rate 1.0, got %f", cfg.Telemetry.SampleRate)
	}
}

func TestLoad_SchedulerTimeout(t *testing.T) {
	os.Clearenv()
	
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	expectedTimeout := 30 * time.Second
	if cfg.Scheduler.Timeout != expectedTimeout {
		t.Errorf("Expected timeout %v, got %v", expectedTimeout, cfg.Scheduler.Timeout)
	}
}


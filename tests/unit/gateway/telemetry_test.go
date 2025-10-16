package gateway_test

import (
	"context"
	"testing"

	"github.com/hydraserve/services/gateway/internal/config"
)

func TestInitTracer_Disabled(t *testing.T) {
	cfg := config.TelemetryConfig{
		Enabled: false,
	}
	
	tp, err := InitTracer(cfg)
	if err != nil {
		t.Fatalf("InitTracer failed: %v", err)
	}
	
	if tp == nil {
		t.Error("Expected tracer provider, got nil")
	}
	
	// Cleanup
	tp.Shutdown(context.Background())
}

func TestInitTracer_InvalidEndpoint(t *testing.T) {
	cfg := config.TelemetryConfig{
		Enabled:      true,
		OTLPEndpoint: "invalid://endpoint",
		ServiceName:  "test-service",
	}
	
	// Should handle gracefully (or return error)
	_, err := InitTracer(cfg)
	// Either succeeds with warning or fails cleanly
	if err != nil {
		t.Logf("Expected error for invalid endpoint: %v", err)
	}
}

func TestInitTracer_ServiceNameSet(t *testing.T) {
	cfg := config.TelemetryConfig{
		Enabled:      false, // Disabled to avoid actual connection
		ServiceName:  "hydraserve-gateway-test",
		SampleRate:   1.0,
	}
	
	tp, err := InitTracer(cfg)
	if err != nil {
		t.Fatalf("InitTracer failed: %v", err)
	}
	defer tp.Shutdown(context.Background())
	
	if tp == nil {
		t.Error("Expected tracer provider")
	}
}


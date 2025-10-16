package gateway_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hydraserve/services/gateway/internal/config"
	"github.com/hydraserve/services/gateway/pkg/logger"
	"github.com/rs/zerolog"
)

func TestGatewayService_HandleCompletion(t *testing.T) {
	cfg := &config.Config{
		Scheduler: config.SchedulerConfig{
			Address: "localhost:50051",
		},
	}

	log := zerolog.Nop()

	// Note: This will fail to connect to scheduler, but we're just testing HTTP handling
	svc, _ := NewGatewayService(cfg, log)
	if svc == nil {
		t.Skip("Skipping test - requires scheduler connection")
	}
	defer svc.Close()

	reqBody := CompletionRequest{
		Model:       "test-model",
		Prompt:      "Test prompt",
		MaxTokens:   100,
		Temperature: 0.7,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/v1/completions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	svc.HandleCompletion(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp CompletionResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if resp.Object != "text_completion" {
		t.Errorf("Expected object 'text_completion', got '%s'", resp.Object)
	}
}

func TestGatewayService_HandleListModels(t *testing.T) {
	cfg := &config.Config{
		Scheduler: config.SchedulerConfig{
			Address: "localhost:50051",
		},
	}

	log := zerolog.Nop()
	svc, _ := NewGatewayService(cfg, log)
	if svc == nil {
		t.Skip("Skipping test - requires scheduler connection")
	}
	defer svc.Close()

	req := httptest.NewRequest("GET", "/v1/models", nil)
	w := httptest.NewRecorder()

	svc.HandleListModels(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestGatewayService_HealthCheck(t *testing.T) {
	cfg := &config.Config{
		Scheduler: config.SchedulerConfig{
			Address: "localhost:50051",
		},
	}

	log := logger.New(logger.Config{Level: "error"})
	svc, err := NewGatewayService(cfg, log)
	if err != nil {
		t.Skip("Skipping test - requires scheduler")
	}
	defer svc.Close()

	ctx := context.Background()
	err = svc.HealthCheck(ctx)

	// Health check should pass even if scheduler is unavailable (checks connection exists)
	if err != nil && err.Error() != "scheduler client not initialized" {
		t.Errorf("Unexpected health check error: %v", err)
	}
}


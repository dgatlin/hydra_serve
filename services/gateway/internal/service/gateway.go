package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/hydraserve/services/gateway/internal/config"
)

// GatewayService handles inference requests
type GatewayService struct {
	config          *config.Config
	logger          zerolog.Logger
	schedulerClient grpc.ClientConnInterface
}

// NewGatewayService creates a new gateway service
func NewGatewayService(cfg *config.Config, log zerolog.Logger) (*GatewayService, error) {
	// Connect to scheduler
	conn, err := grpc.Dial(
		cfg.Scheduler.Address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.WaitForReady(true)),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to scheduler: %w", err)
	}

	return &GatewayService{
		config:          cfg,
		logger:          log,
		schedulerClient: conn,
	}, nil
}

// Close closes the gateway service
func (s *GatewayService) Close() error {
	if conn, ok := s.schedulerClient.(*grpc.ClientConn); ok {
		return conn.Close()
	}
	return nil
}

// HealthCheck checks if the service is healthy
func (s *GatewayService) HealthCheck(ctx context.Context) error {
	// Check scheduler connectivity
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// In a real implementation, call scheduler's health check
	// For now, just check if connection exists
	if s.schedulerClient == nil {
		return fmt.Errorf("scheduler client not initialized")
	}

	return nil
}

// CompletionRequest represents an OpenAI-compatible completion request
type CompletionRequest struct {
	Model       string   `json:"model"`
	Prompt      string   `json:"prompt"`
	MaxTokens   int      `json:"max_tokens,omitempty"`
	Temperature float32  `json:"temperature,omitempty"`
	TopP        float32  `json:"top_p,omitempty"`
	N           int      `json:"n,omitempty"`
	Stream      bool     `json:"stream,omitempty"`
	Stop        []string `json:"stop,omitempty"`
}

// CompletionResponse represents the response
type CompletionResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// Choice represents a completion choice
type Choice struct {
	Text         string `json:"text"`
	Index        int    `json:"index"`
	FinishReason string `json:"finish_reason"`
}

// Usage represents token usage
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ChatCompletionRequest represents a chat completion request
type ChatCompletionRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature float32       `json:"temperature,omitempty"`
	TopP        float32       `json:"top_p,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
	Stop        []string      `json:"stop,omitempty"`
}

// ChatMessage represents a chat message
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	Name    string `json:"name,omitempty"`
}

// HandleCompletion handles text completion requests
func (s *GatewayService) HandleCompletion(w http.ResponseWriter, r *http.Request) {
	var req CompletionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	s.logger.Info().
		Str("model", req.Model).
		Str("prompt", req.Prompt[:min(50, len(req.Prompt))]).
		Bool("stream", req.Stream).
		Msg("Completion request")

	// TODO: Call scheduler to get inference node
	// TODO: Forward request to inference engine
	// TODO: Stream response back to client

	// Placeholder response
	resp := CompletionResponse{
		ID:      generateID(),
		Object:  "text_completion",
		Created: time.Now().Unix(),
		Model:   req.Model,
		Choices: []Choice{
			{
				Text:         "This is a placeholder response. Integration with inference engine pending.",
				Index:        0,
				FinishReason: "stop",
			},
		},
		Usage: Usage{
			PromptTokens:     10,
			CompletionTokens: 20,
			TotalTokens:      30,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleChatCompletion handles chat completion requests
func (s *GatewayService) HandleChatCompletion(w http.ResponseWriter, r *http.Request) {
	var req ChatCompletionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	s.logger.Info().
		Str("model", req.Model).
		Int("messages", len(req.Messages)).
		Bool("stream", req.Stream).
		Msg("Chat completion request")

	// TODO: Implement chat completion
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

// HandleListModels lists available models
func (s *GatewayService) HandleListModels(w http.ResponseWriter, r *http.Request) {
	// TODO: Query scheduler for available models
	models := map[string]interface{}{
		"object": "list",
		"data": []map[string]interface{}{
			{
				"id":      "mistralai/Mistral-7B-v0.1",
				"object":  "model",
				"created": time.Now().Unix(),
				"owned_by": "hydraserve",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models)
}

// HandleGetModel gets information about a specific model
func (s *GatewayService) HandleGetModel(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	modelID := vars["model"]

	// TODO: Query scheduler for model info
	model := map[string]interface{}{
		"id":      modelID,
		"object":  "model",
		"created": time.Now().Unix(),
		"owned_by": "hydraserve",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(model)
}

func generateID() string {
	return fmt.Sprintf("cmpl-%d", time.Now().UnixNano())
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}


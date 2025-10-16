package gateway_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
)

func TestLoggingMiddleware(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	
	middleware := LoggingMiddleware(logger)
	wrapped := middleware(handler)
	
	req := httptest.NewRequest("GET", "/test/path", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	
	wrapped.ServeHTTP(w, req)
	
	// Check that logging occurred
	logOutput := buf.String()
	if logOutput == "" {
		t.Error("Expected log output, got none")
	}
	
	// Verify log contains key information
	if !bytes.Contains(buf.Bytes(), []byte("GET")) {
		t.Error("Log should contain HTTP method")
	}
	
	if !bytes.Contains(buf.Bytes(), []byte("/test/path")) {
		t.Error("Log should contain request path")
	}
}

func TestLoggingMiddleware_RecordsStatusCode(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	
	middleware := LoggingMiddleware(logger)
	wrapped := middleware(handler)
	
	req := httptest.NewRequest("GET", "/notfound", nil)
	w := httptest.NewRecorder()
	
	wrapped.ServeHTTP(w, req)
	
	// Check that 404 status was logged
	if !bytes.Contains(buf.Bytes(), []byte("404")) {
		t.Error("Log should contain status code 404")
	}
}

func TestUnaryLoggingInterceptor(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)
	
	interceptor := UnaryLoggingInterceptor(logger)
	
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "response", nil
	}
	
	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/Method",
	}
	
	resp, err := interceptor(context.Background(), "request", info, handler)
	
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	
	if resp != "response" {
		t.Errorf("Expected 'response', got: %v", resp)
	}
	
	// Verify logging occurred
	logOutput := buf.String()
	if logOutput == "" {
		t.Error("Expected log output, got none")
	}
	
	if !bytes.Contains(buf.Bytes(), []byte("/test.Service/Method")) {
		t.Error("Log should contain gRPC method name")
	}
}

func TestStreamLoggingInterceptor(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)
	
	interceptor := StreamLoggingInterceptor(logger)
	
	handler := func(srv interface{}, stream grpc.ServerStream) error {
		return nil
	}
	
	info := &grpc.StreamServerInfo{
		FullMethod: "/test.Service/StreamMethod",
	}
	
	mockStream := &mockServerStream{}
	
	err := interceptor(nil, mockStream, info, handler)
	
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	
	// Verify logging occurred
	if !bytes.Contains(buf.Bytes(), []byte("/test.Service/StreamMethod")) {
		t.Error("Log should contain gRPC method name")
	}
}

func TestResponseWriter_CapturesStatusCode(t *testing.T) {
	w := httptest.NewRecorder()
	wrapped := &responseWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
	
	wrapped.WriteHeader(http.StatusCreated)
	
	if wrapped.statusCode != http.StatusCreated {
		t.Errorf("Expected status code 201, got %d", wrapped.statusCode)
	}
}

// Mock server stream for testing
type mockServerStream struct {
	grpc.ServerStream
}

func (m *mockServerStream) Context() context.Context {
	return context.Background()
}


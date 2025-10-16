package gateway_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestTracingMiddleware(t *testing.T) {
	// Set up a test tracer
	exporter := tracetest.NewInMemoryExporter()
	tp := trace.NewTracerProvider(
		trace.WithSyncer(exporter),
	)
	otel.SetTracerProvider(tp)
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	
	middleware := TracingMiddleware()
	wrapped := middleware(handler)
	
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("User-Agent", "test-agent")
	w := httptest.NewRecorder()
	
	wrapped.ServeHTTP(w, req)
	
	// Verify span was created
	spans := exporter.GetSpans()
	if len(spans) == 0 {
		t.Fatal("Expected at least one span to be created")
	}
	
	span := spans[0]
	if span.Name != "/test" {
		t.Errorf("Expected span name '/test', got '%s'", span.Name)
	}
	
	// Verify attributes
	attrs := span.Attributes
	foundMethod := false
	foundUserAgent := false
	
	for _, attr := range attrs {
		if string(attr.Key) == "http.method" && attr.Value.AsString() == "GET" {
			foundMethod = true
		}
		if string(attr.Key) == "http.user_agent" && attr.Value.AsString() == "test-agent" {
			foundUserAgent = true
		}
	}
	
	if !foundMethod {
		t.Error("Span should have http.method attribute")
	}
	if !foundUserAgent {
		t.Error("Span should have http.user_agent attribute")
	}
}

func TestTracingMiddleware_CapturesStatusCode(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	tp := trace.NewTracerProvider(
		trace.WithSyncer(exporter),
	)
	otel.SetTracerProvider(tp)
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	
	middleware := TracingMiddleware()
	wrapped := middleware(handler)
	
	req := httptest.NewRequest("GET", "/notfound", nil)
	w := httptest.NewRecorder()
	
	wrapped.ServeHTTP(w, req)
	
	// Verify span captured status code
	spans := exporter.GetSpans()
	if len(spans) == 0 {
		t.Fatal("Expected span to be created")
	}
	
	span := spans[0]
	for _, attr := range span.Attributes {
		if string(attr.Key) == "http.status_code" {
			if attr.Value.AsInt64() != 404 {
				t.Errorf("Expected status code 404, got %d", attr.Value.AsInt64())
			}
			return
		}
	}
	
	t.Error("Span should have http.status_code attribute")
}


package batcher

import (
	"context"
	"testing"
	"time"

	"github.com/hydraserve/services/scheduler/internal/config"
)

func TestNew(t *testing.T) {
	cfg := config.BatchingConfig{
		Enabled:      true,
		MaxBatchSize: 32,
		BatchTimeout: 100 * time.Millisecond,
		MinBatchSize: 1,
	}
	
	b := New(cfg)
	
	if b == nil {
		t.Fatal("Expected non-nil batcher")
	}
	
	defer b.Close()
}

func TestAdd_BatchingDisabled(t *testing.T) {
	cfg := config.BatchingConfig{
		Enabled: false,
	}
	
	b := New(cfg)
	defer b.Close()
	
	req := Request{
		ID:      "req-1",
		ModelID: "model-a",
	}
	
	batchID, err := b.Add(req)
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	
	// When disabled, should return empty batch ID
	if batchID != "" {
		t.Errorf("Expected empty batch ID when disabled, got '%s'", batchID)
	}
}

func TestAdd_BatchFull(t *testing.T) {
	cfg := config.BatchingConfig{
		Enabled:      true,
		MaxBatchSize: 3,
		BatchTimeout: 1 * time.Second,
		MinBatchSize: 1,
	}
	
	b := New(cfg)
	defer b.Close()
	
	// Add requests until batch is full
	for i := 0; i < 3; i++ {
		req := Request{
			ID:      "req-" + string(rune('A'+i)),
			ModelID: "model-a",
		}
		
		b.Add(req)
	}
	
	// Batch should be ready
	select {
	case batch := <-b.batchReady:
		if len(batch.Requests) != 3 {
			t.Errorf("Expected batch size 3, got %d", len(batch.Requests))
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Expected batch to be ready immediately when full")
	}
}

func TestAdd_BatchTimeout(t *testing.T) {
	cfg := config.BatchingConfig{
		Enabled:      true,
		MaxBatchSize: 10,
		BatchTimeout: 50 * time.Millisecond,
		MinBatchSize: 1,
	}
	
	b := New(cfg)
	defer b.Close()
	
	// Add single request
	req := Request{
		ID:      "req-1",
		ModelID: "model-a",
	}
	
	b.Add(req)
	
	// Wait for timeout
	select {
	case batch := <-b.batchReady:
		if len(batch.Requests) != 1 {
			t.Errorf("Expected batch size 1, got %d", len(batch.Requests))
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("Expected batch to be flushed after timeout")
	}
}

func TestAdd_MultipleModels(t *testing.T) {
	cfg := config.BatchingConfig{
		Enabled:      true,
		MaxBatchSize: 5,
		BatchTimeout: 1 * time.Second,
		MinBatchSize: 1,
	}
	
	b := New(cfg)
	defer b.Close()
	
	// Add requests for different models
	b.Add(Request{ID: "req-1", ModelID: "model-a"})
	b.Add(Request{ID: "req-2", ModelID: "model-a"})
	b.Add(Request{ID: "req-3", ModelID: "model-b"})
	
	// Should create separate batches per model
	// (Implementation detail - batches are keyed by model)
}

func TestGetBatch(t *testing.T) {
	cfg := config.BatchingConfig{
		Enabled:      true,
		MaxBatchSize: 2,
		BatchTimeout: 1 * time.Second,
		MinBatchSize: 1,
	}
	
	b := New(cfg)
	defer b.Close()
	
	// Add requests to fill batch
	b.Add(Request{ID: "req-1", ModelID: "model-a"})
	b.Add(Request{ID: "req-2", ModelID: "model-a"})
	
	// Get batch (blocking)
	batch := b.GetBatch()
	
	if batch == nil {
		t.Fatal("Expected non-nil batch")
	}
	
	if len(batch.Requests) != 2 {
		t.Errorf("Expected 2 requests in batch, got %d", len(batch.Requests))
	}
}

func TestGenerateBatchID(t *testing.T) {
	id1 := generateBatchID()
	time.Sleep(10 * time.Millisecond)
	id2 := generateBatchID()
	
	if id1 == id2 {
		t.Error("Batch IDs should be unique")
	}
	
	if id1 == "" || id2 == "" {
		t.Error("Batch IDs should not be empty")
	}
}

func TestFlushExpiredBatches(t *testing.T) {
	cfg := config.BatchingConfig{
		Enabled:      true,
		MaxBatchSize: 10,
		BatchTimeout: 50 * time.Millisecond,
		MinBatchSize: 2,
	}
	
	b := New(cfg)
	defer b.Close()
	
	// Add requests (not enough to trigger size flush)
	b.Add(Request{ID: "req-1", ModelID: "model-a"})
	b.Add(Request{ID: "req-2", ModelID: "model-a"})
	
	// Wait for timeout flush
	select {
	case batch := <-b.batchReady:
		if len(batch.Requests) != 2 {
			t.Errorf("Expected 2 requests, got %d", len(batch.Requests))
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("Batch should be flushed after timeout")
	}
}

func TestBatcher_ConcurrentAdd(t *testing.T) {
	cfg := config.BatchingConfig{
		Enabled:      true,
		MaxBatchSize: 100,
		BatchTimeout: 1 * time.Second,
		MinBatchSize: 1,
	}
	
	b := New(cfg)
	defer b.Close()
	
	// Add requests concurrently
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(n int) {
			for j := 0; j < 5; j++ {
				b.Add(Request{
					ID:      "req-" + string(rune('A'+n)) + string(rune('0'+j)),
					ModelID: "model-a",
				})
			}
			done <- true
		}(i)
	}
	
	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}
	
	// Should have 50 total requests added
	// (Verification would require exposing internal state or batch results)
}


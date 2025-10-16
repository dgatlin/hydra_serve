package batcher

import (
	"context"
	"sync"
	"time"

	"github.com/hydraserve/services/scheduler/internal/config"
)

// Batch represents a group of requests
type Batch struct {
	ID        string
	Requests  []Request
	CreatedAt time.Time
	NodeID    string
}

// Request represents a request in a batch
type Request struct {
	ID        string
	ModelID   string
	Priority  int
	Timestamp time.Time
	Context   context.Context
	Response  chan<- *BatchResult
}

// BatchResult represents the result for a batched request
type BatchResult struct {
	BatchID string
	NodeID  string
	Error   error
}

// Batcher manages micro-batching of requests
type Batcher struct {
	config     config.BatchingConfig
	batches    map[string]*Batch
	mu         sync.RWMutex
	done       chan struct{}
	batchReady chan *Batch
}

// New creates a new batcher
func New(cfg config.BatchingConfig) *Batcher {
	b := &Batcher{
		config:     cfg,
		batches:    make(map[string]*Batch),
		done:       make(chan struct{}),
		batchReady: make(chan *Batch, 100),
	}

	if cfg.Enabled {
		go b.flushWorker()
	}

	return b
}

// Add adds a request to a batch
func (b *Batcher) Add(req Request) (string, error) {
	if !b.config.Enabled {
		// Batching disabled, return immediately
		return "", nil
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	// Find or create batch for this model
	batchKey := req.ModelID
	batch, exists := b.batches[batchKey]

	if !exists {
		batch = &Batch{
			ID:        generateBatchID(),
			Requests:  make([]Request, 0, b.config.MaxBatchSize),
			CreatedAt: time.Now(),
		}
		b.batches[batchKey] = batch
	}

	// Add request to batch
	batch.Requests = append(batch.Requests, req)

	// Check if batch is ready
	if len(batch.Requests) >= b.config.MaxBatchSize {
		// Batch is full, flush it
		delete(b.batches, batchKey)
		b.batchReady <- batch
		return batch.ID, nil
	}

	return batch.ID, nil
}

// GetBatch retrieves a ready batch (blocking)
func (b *Batcher) GetBatch() *Batch {
	return <-b.batchReady
}

// Close stops the batcher
func (b *Batcher) Close() {
	close(b.done)
}

func (b *Batcher) flushWorker() {
	ticker := time.NewTicker(b.config.BatchTimeout)
	defer ticker.Stop()

	for {
		select {
		case <-b.done:
			return
		case <-ticker.C:
			b.flushExpiredBatches()
		}
	}
}

func (b *Batcher) flushExpiredBatches() {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()

	for key, batch := range b.batches {
		// Flush if batch has reached minimum size and timeout
		if len(batch.Requests) >= b.config.MinBatchSize &&
			now.Sub(batch.CreatedAt) >= b.config.BatchTimeout {
			delete(b.batches, key)
			b.batchReady <- batch
		}
	}
}

func generateBatchID() string {
	return time.Now().Format("20060102150405.000")
}


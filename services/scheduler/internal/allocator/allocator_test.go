package allocator

import (
	"testing"

	"github.com/hydraserve/services/scheduler/internal/registry"
)

func TestAllocator_Allocate(t *testing.T) {
	reg := registry.New()

	// Register test nodes
	nodes := []*registry.Node{
		{
			ID:      "node-1",
			Name:    "test-node-1",
			Address: "localhost",
			Port:    8001,
			Status:  registry.StatusReady,
			Resources: registry.Resources{
				TotalGPUs:         2,
				AvailableGPUs:     2,
				TotalGPUMemoryMB:  16384,
				AvailableMemoryMB: 16384,
				GPUUtilization:    0.0,
				ActiveRequests:    0,
			},
			LoadedModels: []string{"model-a"},
		},
		{
			ID:      "node-2",
			Name:    "test-node-2",
			Address: "localhost",
			Port:    8002,
			Status:  registry.StatusReady,
			Resources: registry.Resources{
				TotalGPUs:         2,
				AvailableGPUs:     1,
				TotalGPUMemoryMB:  16384,
				AvailableMemoryMB: 8192,
				GPUUtilization:    50.0,
				ActiveRequests:    2,
			},
			LoadedModels: []string{"model-b"},
		},
	}

	for _, node := range nodes {
		reg.Register(node)
	}

	alloc := New(reg, StrategyLeastLoaded, true)

	req := Request{
		RequestID: "test-req-1",
		ModelID:   "model-a",
		ResourcesNeeded: Resources{
			GPUCount:    1,
			GPUMemoryMB: 8192,
		},
	}

	result, err := alloc.Allocate(req)
	if err != nil {
		t.Fatalf("Allocation failed: %v", err)
	}

	if result.Node.ID != "node-1" {
		t.Errorf("Expected node-1 (has model-a and less loaded), got %s", result.Node.ID)
	}
}

func TestAllocator_LeastLoaded(t *testing.T) {
	reg := registry.New()

	nodes := []*registry.Node{
		{
			ID:     "node-1",
			Status: registry.StatusReady,
			Resources: registry.Resources{
				TotalGPUs:         2,
				AvailableGPUs:     2,
				GPUUtilization:    10.0,
				ActiveRequests:    1,
				TotalGPUMemoryMB:  16384, // 16GB total
				AvailableMemoryMB: 16384, // 16GB available
			},
		},
		{
			ID:     "node-2",
			Status: registry.StatusReady,
			Resources: registry.Resources{
				TotalGPUs:         2,
				AvailableGPUs:     1,
				GPUUtilization:    80.0,
				ActiveRequests:    5,
				TotalGPUMemoryMB:  16384, // 16GB total
				AvailableMemoryMB: 8192,  // 8GB available
			},
		},
	}

	for _, node := range nodes {
		reg.Register(node)
	}

	alloc := New(reg, StrategyLeastLoaded, false)

	req := Request{
		RequestID: "test-req-1",
		ModelID:   "test-model",
		ResourcesNeeded: Resources{
			GPUCount:    1,
			GPUMemoryMB: 4096,
		},
	}

	result, err := alloc.Allocate(req)
	if err != nil {
		t.Fatalf("Allocation failed: %v", err)
	}

	if result.Node.ID != "node-1" {
		t.Errorf("Expected least loaded node (node-1), got %s", result.Node.ID)
	}
}

func TestAllocator_NoAvailableNodes(t *testing.T) {
	reg := registry.New()
	alloc := New(reg, StrategyLeastLoaded, false)

	req := Request{
		RequestID: "test-req-1",
		ModelID:   "test-model",
		ResourcesNeeded: Resources{
			GPUCount:    1,
			GPUMemoryMB: 4096,
		},
	}

	_, err := alloc.Allocate(req)
	if err == nil {
		t.Error("Expected error for no available nodes")
	}
}


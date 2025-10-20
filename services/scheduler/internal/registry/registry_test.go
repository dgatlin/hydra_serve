package registry

import (
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	reg := New()
	
	if reg == nil {
		t.Fatal("Expected non-nil registry")
	}
	
	if reg.nodes == nil {
		t.Error("Expected initialized nodes map")
	}
}

func TestRegister_NewNode(t *testing.T) {
	reg := New()
	
	node := &Node{
		ID:      "test-node-1",
		Name:    "test-node",
		Address: "localhost",
		Port:    8001,
		Status:  StatusReady,
		Resources: Resources{
			TotalGPUs:     2,
			AvailableGPUs: 2,
		},
	}
	
	err := reg.Register(node)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	
	// Verify node was added
	retrieved, err := reg.GetNode("test-node-1")
	if err != nil {
		t.Fatalf("GetNode failed: %v", err)
	}
	
	if retrieved.ID != "test-node-1" {
		t.Errorf("Expected ID 'test-node-1', got '%s'", retrieved.ID)
	}
}

func TestRegister_UpdateExistingNode(t *testing.T) {
	reg := New()
	
	node := &Node{
		ID:     "test-node-1",
		Status: StatusReady,
		Resources: Resources{
			TotalGPUs:      2,
			AvailableGPUs:  2,
			ActiveRequests: 0,
		},
	}
	
	reg.Register(node)
	
	// Update node status
	node.Status = StatusBusy
	node.Resources.ActiveRequests = 5
	
	err := reg.Register(node)
	if err != nil {
		t.Fatalf("Register update failed: %v", err)
	}
	
	// Verify update
	retrieved, _ := reg.GetNode("test-node-1")
	if retrieved.Status != StatusBusy {
		t.Error("Expected status to be updated to Busy")
	}
	
	if retrieved.Resources.ActiveRequests != 5 {
		t.Errorf("Expected 5 active requests, got %d", retrieved.Resources.ActiveRequests)
	}
}

func TestRegister_EmptyID(t *testing.T) {
	reg := New()
	
	node := &Node{
		ID: "",
	}
	
	err := reg.Register(node)
	if err == nil {
		t.Error("Expected error for empty node ID")
	}
}

func TestUnregister(t *testing.T) {
	reg := New()
	
	node := &Node{
		ID:     "test-node-1",
		Status: StatusReady,
	}
	
	reg.Register(node)
	
	err := reg.Unregister("test-node-1")
	if err != nil {
		t.Fatalf("Unregister failed: %v", err)
	}
	
	// Verify node was removed
	_, err = reg.GetNode("test-node-1")
	if err == nil {
		t.Error("Expected error when getting unregistered node")
	}
}

func TestUnregister_NonExistentNode(t *testing.T) {
	reg := New()
	
	err := reg.Unregister("non-existent")
	if err == nil {
		t.Error("Expected error when unregistering non-existent node")
	}
}

func TestUpdateStatus(t *testing.T) {
	reg := New()
	
	node := &Node{
		ID:     "test-node-1",
		Status: StatusReady,
		Resources: Resources{
			ActiveRequests: 0,
		},
	}
	
	reg.Register(node)
	
	newStatus := StatusBusy
	newResources := Resources{
		TotalGPUs:      2,
		AvailableGPUs:  1,
		ActiveRequests: 3,
	}
	
	err := reg.UpdateStatus("test-node-1", newStatus, newResources)
	if err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}
	
	// Verify update
	retrieved, _ := reg.GetNode("test-node-1")
	if retrieved.Status != StatusBusy {
		t.Error("Expected status Busy")
	}
	if retrieved.Resources.ActiveRequests != 3 {
		t.Errorf("Expected 3 active requests, got %d", retrieved.Resources.ActiveRequests)
	}
}

func TestListNodes(t *testing.T) {
	reg := New()
	
	for i := 0; i < 3; i++ {
		node := &Node{
			ID:     string(rune('A' + i)),
			Status: StatusReady,
		}
		reg.Register(node)
	}
	
	nodes := reg.ListNodes()
	if len(nodes) != 3 {
		t.Errorf("Expected 3 nodes, got %d", len(nodes))
	}
}

func TestListReadyNodes(t *testing.T) {
	reg := New()
	
	reg.Register(&Node{ID: "ready-1", Status: StatusReady, Resources: Resources{AvailableGPUs: 1}})
	reg.Register(&Node{ID: "ready-2", Status: StatusReady, Resources: Resources{AvailableGPUs: 2}})
	reg.Register(&Node{ID: "busy-1", Status: StatusBusy, Resources: Resources{AvailableGPUs: 0}})
	reg.Register(&Node{ID: "offline-1", Status: StatusOffline, Resources: Resources{AvailableGPUs: 0}})
	
	readyNodes := reg.ListReadyNodes()
	
	if len(readyNodes) != 2 {
		t.Errorf("Expected 2 ready nodes, got %d", len(readyNodes))
	}
	
	// Verify all are ready and have GPUs
	for _, node := range readyNodes {
		if node.Status != StatusReady {
			t.Errorf("Node %s should be ready", node.ID)
		}
		if node.Resources.AvailableGPUs == 0 {
			t.Errorf("Ready node %s should have available GPUs", node.ID)
		}
	}
}

func TestFindNodesWithModel(t *testing.T) {
	reg := New()
	
	reg.Register(&Node{
		ID:           "node-1",
		Status:       StatusReady,
		LoadedModels: []string{"model-a", "model-b"},
	})
	reg.Register(&Node{
		ID:           "node-2",
		Status:       StatusReady,
		LoadedModels: []string{"model-b", "model-c"},
	})
	reg.Register(&Node{
		ID:           "node-3",
		Status:       StatusReady,
		LoadedModels: []string{"model-c"},
	})
	
	// Find nodes with model-b
	nodes := reg.FindNodesWithModel("model-b")
	
	if len(nodes) != 2 {
		t.Errorf("Expected 2 nodes with model-b, got %d", len(nodes))
	}
	
	// Find nodes with model-a
	nodes = reg.FindNodesWithModel("model-a")
	if len(nodes) != 1 {
		t.Errorf("Expected 1 node with model-a, got %d", len(nodes))
	}
	
	// Find nodes with non-existent model
	nodes = reg.FindNodesWithModel("model-x")
	if len(nodes) != 0 {
		t.Errorf("Expected 0 nodes with model-x, got %d", len(nodes))
	}
}

func TestCleanupStaleNodes(t *testing.T) {
	reg := New()
	
	now := time.Now()
	
	// Create nodes
	staleNode := &Node{
		ID:     "stale-1",
		Status: StatusReady,
	}
	
	freshNode := &Node{
		ID:     "fresh-1",
		Status: StatusReady,
	}
	
	reg.Register(staleNode)
	reg.Register(freshNode)
	
	// Manually set LastHeartbeat after registration to simulate staleness
	reg.nodes["stale-1"].LastHeartbeat = now.Add(-2 * time.Minute)
	reg.nodes["fresh-1"].LastHeartbeat = now
	
	// Cleanup with 1 minute timeout
	removed := reg.CleanupStaleNodes(1 * time.Minute)
	
	if removed != 1 {
		t.Errorf("Expected 1 stale node removed, got %d", removed)
	}
	
	// Verify stale node is gone
	_, err := reg.GetNode("stale-1")
	if err == nil {
		t.Error("Stale node should have been removed")
	}
	
	// Verify fresh node remains
	_, err = reg.GetNode("fresh-1")
	if err != nil {
		t.Error("Fresh node should still exist")
	}
}

func TestGetMetrics(t *testing.T) {
	reg := New()
	
	reg.Register(&Node{
		ID:     "node-1",
		Status: StatusReady,
		Resources: Resources{
			TotalGPUs:      2,
			AvailableGPUs:  1,
			ActiveRequests: 3,
		},
	})
	reg.Register(&Node{
		ID:     "node-2",
		Status: StatusBusy,
		Resources: Resources{
			TotalGPUs:      2,
			AvailableGPUs:  0,
			ActiveRequests: 5,
		},
	})
	
	metrics := reg.GetMetrics()
	
	if metrics.TotalNodes != 2 {
		t.Errorf("Expected 2 total nodes, got %d", metrics.TotalNodes)
	}
	
	if metrics.ReadyNodes != 1 {
		t.Errorf("Expected 1 ready node, got %d", metrics.ReadyNodes)
	}
	
	if metrics.BusyNodes != 1 {
		t.Errorf("Expected 1 busy node, got %d", metrics.BusyNodes)
	}
	
	if metrics.TotalGPUs != 4 {
		t.Errorf("Expected 4 total GPUs, got %d", metrics.TotalGPUs)
	}
	
	if metrics.AvailableGPUs != 1 {
		t.Errorf("Expected 1 available GPU, got %d", metrics.AvailableGPUs)
	}
	
	if metrics.ActiveRequests != 8 {
		t.Errorf("Expected 8 active requests, got %d", metrics.ActiveRequests)
	}
	
	// GPU utilization should be 75% (3 of 4 GPUs in use)
	expectedUtilization := 75.0
	if metrics.AvgGPUUtilization != expectedUtilization {
		t.Errorf("Expected %.1f%% GPU utilization, got %.1f%%", expectedUtilization, metrics.AvgGPUUtilization)
	}
}


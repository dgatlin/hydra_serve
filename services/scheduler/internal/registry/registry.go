package registry

import (
	"fmt"
	"sync"
	"time"
)

// Node represents an inference node
type Node struct {
	ID           string
	Name         string
	Address      string
	Port         int
	Status       NodeStatus
	Resources    Resources
	LoadedModels []string
	Capabilities Capabilities
	LastHeartbeat time.Time
	CreatedAt    time.Time
}

// NodeStatus represents node availability
type NodeStatus int

const (
	StatusUnknown NodeStatus = iota
	StatusReady
	StatusBusy
	StatusDraining
	StatusOffline
)

// Resources tracks node resource usage
type Resources struct {
	TotalGPUs         int
	AvailableGPUs     int
	TotalGPUMemoryMB  int64
	AvailableMemoryMB int64
	GPUUtilization    float64
	ActiveRequests    int
}

// Capabilities describes what the node supports
type Capabilities struct {
	SupportedModels        []string
	SupportedBackends      []string
	SupportsLoRA           bool
	SupportedQuantizations []string
	MaxBatchSize           int64
}

// Registry manages the collection of inference nodes
type Registry struct {
	nodes map[string]*Node
	mu    sync.RWMutex
}

// New creates a new node registry
func New() *Registry {
	return &Registry{
		nodes: make(map[string]*Node),
	}
}

// Register adds or updates a node
func (r *Registry) Register(node *Node) error {
	if node.ID == "" {
		return fmt.Errorf("node ID is required")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if existing, exists := r.nodes[node.ID]; exists {
		// Update existing node
		existing.Status = node.Status
		existing.Resources = node.Resources
		existing.LoadedModels = node.LoadedModels
		existing.LastHeartbeat = time.Now()
	} else {
		// Add new node
		node.CreatedAt = time.Now()
		node.LastHeartbeat = time.Now()
		r.nodes[node.ID] = node
	}

	return nil
}

// Unregister removes a node
func (r *Registry) Unregister(nodeID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.nodes[nodeID]; !exists {
		return fmt.Errorf("node not found: %s", nodeID)
	}

	delete(r.nodes, nodeID)
	return nil
}

// UpdateStatus updates a node's status
func (r *Registry) UpdateStatus(nodeID string, status NodeStatus, resources Resources) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	node, exists := r.nodes[nodeID]
	if !exists {
		return fmt.Errorf("node not found: %s", nodeID)
	}

	node.Status = status
	node.Resources = resources
	node.LastHeartbeat = time.Now()

	return nil
}

// GetNode retrieves a node by ID
func (r *Registry) GetNode(nodeID string) (*Node, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	node, exists := r.nodes[nodeID]
	if !exists {
		return nil, fmt.Errorf("node not found: %s", nodeID)
	}

	return node, nil
}

// ListNodes returns all nodes
func (r *Registry) ListNodes() []*Node {
	r.mu.RLock()
	defer r.mu.RUnlock()

	nodes := make([]*Node, 0, len(r.nodes))
	for _, node := range r.nodes {
		nodes = append(nodes, node)
	}

	return nodes
}

// ListReadyNodes returns nodes that are ready to accept requests
func (r *Registry) ListReadyNodes() []*Node {
	r.mu.RLock()
	defer r.mu.RUnlock()

	nodes := make([]*Node, 0)
	for _, node := range r.nodes {
		if node.Status == StatusReady && node.Resources.AvailableGPUs > 0 {
			nodes = append(nodes, node)
		}
	}

	return nodes
}

// FindNodesWithModel returns nodes that have a specific model loaded
func (r *Registry) FindNodesWithModel(modelID string) []*Node {
	r.mu.RLock()
	defer r.mu.RUnlock()

	nodes := make([]*Node, 0)
	for _, node := range r.nodes {
		if node.Status == StatusReady {
			for _, loadedModel := range node.LoadedModels {
				if loadedModel == modelID {
					nodes = append(nodes, node)
					break
				}
			}
		}
	}

	return nodes
}

// CleanupStaleNodes removes nodes that haven't sent heartbeats
func (r *Registry) CleanupStaleNodes(timeout time.Duration) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	removed := 0
	now := time.Now()

	for id, node := range r.nodes {
		if now.Sub(node.LastHeartbeat) > timeout {
			delete(r.nodes, id)
			removed++
		}
	}

	return removed
}

// GetMetrics returns aggregate metrics for all nodes
func (r *Registry) GetMetrics() Metrics {
	r.mu.RLock()
	defer r.mu.RUnlock()

	metrics := Metrics{}

	for _, node := range r.nodes {
		metrics.TotalNodes++

		switch node.Status {
		case StatusReady:
			metrics.ReadyNodes++
		case StatusBusy:
			metrics.BusyNodes++
		case StatusDraining:
			metrics.DrainingNodes++
		case StatusOffline:
			metrics.OfflineNodes++
		}

		metrics.TotalGPUs += node.Resources.TotalGPUs
		metrics.AvailableGPUs += node.Resources.AvailableGPUs
		metrics.ActiveRequests += node.Resources.ActiveRequests
	}

	if metrics.TotalGPUs > 0 {
		metrics.AvgGPUUtilization = float64(metrics.TotalGPUs-metrics.AvailableGPUs) / float64(metrics.TotalGPUs) * 100
	}

	return metrics
}

// Metrics represents aggregate cluster metrics
type Metrics struct {
	TotalNodes         int
	ReadyNodes         int
	BusyNodes          int
	DrainingNodes      int
	OfflineNodes       int
	TotalGPUs          int
	AvailableGPUs      int
	ActiveRequests     int
	AvgGPUUtilization  float64
}


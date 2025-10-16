package allocator

import (
	"fmt"
	"hash/fnv"
	"sort"

	"github.com/hydraserve/services/scheduler/internal/registry"
)

// Strategy defines the placement strategy
type Strategy string

const (
	StrategyRoundRobin     Strategy = "round_robin"
	StrategyLeastLoaded    Strategy = "least_loaded"
	StrategyConsistentHash Strategy = "consistent_hash"
	StrategyAffinity       Strategy = "affinity"
)

// Allocator handles node selection for inference requests
type Allocator struct {
	registry         *registry.Registry
	strategy         Strategy
	preferCachedModel bool
	roundRobinIndex  int
}

// New creates a new allocator
func New(reg *registry.Registry, strategy Strategy, preferCachedModel bool) *Allocator {
	return &Allocator{
		registry:          reg,
		strategy:          strategy,
		preferCachedModel: preferCachedModel,
		roundRobinIndex:   0,
	}
}

// Request represents a scheduling request
type Request struct {
	RequestID       string
	ModelID         string
	SessionID       string
	ResourcesNeeded Resources
}

// Resources represents required resources
type Resources struct {
	GPUCount       int
	GPUMemoryMB    int64
	CPUCores       int
	SystemMemoryMB int64
}

// Result represents the allocation result
type Result struct {
	Node           *registry.Node
	EstimatedWaitMS int64
	BatchID        string
}

// Allocate selects a node for the given request
func (a *Allocator) Allocate(req Request) (*Result, error) {
	// First, try to find nodes with the model already loaded
	var candidateNodes []*registry.Node

	if a.preferCachedModel {
		candidateNodes = a.registry.FindNodesWithModel(req.ModelID)
	}

	// If no nodes have the model loaded, get all ready nodes
	if len(candidateNodes) == 0 {
		candidateNodes = a.registry.ListReadyNodes()
	}

	if len(candidateNodes) == 0 {
		return nil, fmt.Errorf("no available nodes")
	}

	// Filter nodes by resource requirements
	candidateNodes = a.filterByResources(candidateNodes, req.ResourcesNeeded)
	if len(candidateNodes) == 0 {
		return nil, fmt.Errorf("no nodes meet resource requirements")
	}

	// Select node based on strategy
	var selectedNode *registry.Node
	var err error

	switch a.strategy {
	case StrategyRoundRobin:
		selectedNode = a.selectRoundRobin(candidateNodes)
	case StrategyLeastLoaded:
		selectedNode = a.selectLeastLoaded(candidateNodes)
	case StrategyConsistentHash:
		selectedNode = a.selectConsistentHash(candidateNodes, req.SessionID)
	case StrategyAffinity:
		selectedNode = a.selectAffinity(candidateNodes, req.SessionID)
	default:
		selectedNode = a.selectLeastLoaded(candidateNodes)
	}

	if selectedNode == nil {
		return nil, fmt.Errorf("failed to select node")
	}

	// Calculate estimated wait time
	estimatedWait := a.calculateWaitTime(selectedNode)

	return &Result{
		Node:            selectedNode,
		EstimatedWaitMS: estimatedWait,
		BatchID:         fmt.Sprintf("batch-%s-%d", selectedNode.ID, len(candidateNodes)),
	}, err
}

func (a *Allocator) filterByResources(nodes []*registry.Node, required Resources) []*registry.Node {
	filtered := make([]*registry.Node, 0)

	for _, node := range nodes {
		if node.Resources.AvailableGPUs >= required.GPUCount &&
			node.Resources.AvailableMemoryMB >= required.GPUMemoryMB {
			filtered = append(filtered, node)
		}
	}

	return filtered
}

func (a *Allocator) selectRoundRobin(nodes []*registry.Node) *registry.Node {
	if len(nodes) == 0 {
		return nil
	}

	selected := nodes[a.roundRobinIndex%len(nodes)]
	a.roundRobinIndex++

	return selected
}

func (a *Allocator) selectLeastLoaded(nodes []*registry.Node) *registry.Node {
	if len(nodes) == 0 {
		return nil
	}

	// Sort by load (active requests and GPU utilization)
	sort.Slice(nodes, func(i, j int) bool {
		scoreI := a.calculateLoadScore(nodes[i])
		scoreJ := a.calculateLoadScore(nodes[j])
		return scoreI < scoreJ
	})

	return nodes[0]
}

func (a *Allocator) selectConsistentHash(nodes []*registry.Node, sessionID string) *registry.Node {
	if len(nodes) == 0 {
		return nil
	}

	if sessionID == "" {
		return a.selectLeastLoaded(nodes)
	}

	// Hash session ID to select node
	hash := fnv.New32a()
	hash.Write([]byte(sessionID))
	index := int(hash.Sum32()) % len(nodes)

	return nodes[index]
}

func (a *Allocator) selectAffinity(nodes []*registry.Node, sessionID string) *registry.Node {
	// Affinity is similar to consistent hash but with fallback to least loaded
	if sessionID != "" {
		node := a.selectConsistentHash(nodes, sessionID)
		if node.Resources.AvailableGPUs > 0 {
			return node
		}
	}

	return a.selectLeastLoaded(nodes)
}

func (a *Allocator) calculateLoadScore(node *registry.Node) float64 {
	// Lower score is better
	// Consider: active requests, GPU utilization, available memory
	
	requestWeight := float64(node.Resources.ActiveRequests) * 10.0
	gpuWeight := node.Resources.GPUUtilization * 5.0
	
	// Factor in available resources (more available = lower score)
	availableGPUFactor := 1.0
	if node.Resources.TotalGPUs > 0 {
		availableGPUFactor = 1.0 - (float64(node.Resources.AvailableGPUs) / float64(node.Resources.TotalGPUs))
	}

	return requestWeight + gpuWeight + (availableGPUFactor * 20.0)
}

func (a *Allocator) calculateWaitTime(node *registry.Node) int64 {
	// Estimate wait time based on active requests and GPU utilization
	baseLatency := int64(50) // 50ms base

	// Add delay based on active requests
	queueDelay := int64(node.Resources.ActiveRequests) * 100

	// Add delay based on GPU utilization
	utilizationDelay := int64(node.Resources.GPUUtilization * 10)

	return baseLatency + queueDelay + utilizationDelay
}


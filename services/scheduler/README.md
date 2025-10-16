# Scheduler Service

The Scheduler service orchestrates GPU allocation and request routing across inference nodes.

## Features

- **Node Registry** - Tracks available inference nodes
- **Resource Allocation** - GPU assignment and load balancing
- **Placement Strategies**:
  - Round Robin
  - Least Loaded
  - Consistent Hashing (session affinity)
  - Affinity-based
- **Micro-batching** - Groups compatible requests for efficiency
- **Health Checks** - Automatic cleanup of stale nodes
- **Observability** - Prometheus metrics and OpenTelemetry tracing

## Configuration

### Environment Variables

```bash
export GRPC_PORT=50051
export SCHEDULING_STRATEGY=least_loaded
export OTLP_ENDPOINT=otel-collector:4317
```

### Config File

```yaml
grpc_port: 50051
log_level: info

scheduling:
  strategy: least_loaded
  prefer_cached_model: true
  node_health_check_period: 30s
  node_timeout: 60s

batching:
  enabled: true
  max_batch_size: 32
  batch_timeout: 100ms
  min_batch_size: 1

telemetry:
  enabled: true
  otlp_endpoint: otel-collector:4317
  service_name: hydraserve-scheduler
  sample_rate: 1.0
  metrics_port: 2112
```

## Building

```bash
go build -o bin/scheduler ./cmd/scheduler
```

## Running

```bash
./bin/scheduler
```

## Docker

```bash
docker build -t hydraserve-scheduler .
docker run -p 50051:50051 -p 2112:2112 hydraserve-scheduler
```

## Architecture

### Node Registry

Maintains a real-time inventory of inference nodes with:
- Resource availability (GPUs, memory)
- Loaded models
- Performance metrics
- Health status

### Allocator

Selects optimal nodes based on:
- Resource requirements
- Model availability
- Current load
- Session affinity

### Batcher

Groups requests for efficient batch processing:
- Dynamic batch sizing
- Timeout-based flushing
- Model-specific batching

## API

### ScheduleInference

Assigns a request to an inference node.

### RegisterNode

Registers a new inference node with capabilities.

### UnregisterNode

Removes a node from scheduling.

### UpdateNodeStatus

Updates node resource status (heartbeat).

### GetNodeMetrics

Retrieves metrics for all nodes.

## Metrics

Available at `/metrics`:

- `scheduler_nodes_total` - Total registered nodes
- `scheduler_nodes_ready` - Nodes ready for requests
- `scheduler_gpus_available` - Available GPU count
- `scheduler_requests_total` - Total scheduled requests
- `scheduler_scheduling_duration_seconds` - Scheduling latency

## Testing

```bash
go test ./... -v
```


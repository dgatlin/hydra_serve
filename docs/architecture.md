# HydraServe Architecture

## System Overview

HydraServe is a distributed inference platform designed to efficiently serve large language models across multiple GPUs and nodes. The system follows a microservices architecture with clear separation of concerns.

## Architecture Diagram

```
┌───────────────────────────────────────────────────────────────┐
│                         Client Layer                          │
│  HTTP/gRPC Clients, SDKs, CLI Tools                          │
└───────────────────────────┬───────────────────────────────────┘
                            │
                            ▼
┌───────────────────────────────────────────────────────────────┐
│                    Gateway Service (Go)                       │
│  • Request validation and authentication                      │
│  • Protocol translation (HTTP ↔ gRPC)                        │
│  • Token streaming and response aggregation                   │
│  • Rate limiting and quota management                         │
└───────────────────────────┬───────────────────────────────────┘
                            │
                            ▼
┌───────────────────────────────────────────────────────────────┐
│                   Scheduler Service (Go)                      │
│  • GPU resource tracking and allocation                       │
│  • Micro-batching and request queueing                        │
│  • Load balancing across inference nodes                      │
│  • Dynamic scaling decisions                                  │
│  • Consistent hashing for session affinity                    │
└─────────────┬─────────────────────┬───────────────────────────┘
              │                     │
              ▼                     ▼
┌─────────────────────┐   ┌─────────────────────┐
│ Inference Engine    │   │  KV-Cache Service   │
│ (Python/FastAPI)    │◄─►│  (Go + Redis)       │
│                     │   │                     │
│ • vLLM serving      │   │ • Attention cache   │
│ • TensorRT-LLM      │   │ • Cross-session     │
│ • Model loading     │   │   state reuse       │
│ • LoRA hot-swap     │   │ • Sharding logic    │
│ • QLoRA quantization│   │ • Eviction policy   │
│ • Token generation  │   │ • Node sync         │
└─────────────────────┘   └─────────────────────┘
              │
              ▼
┌───────────────────────────────────────────────────────────────┐
│                 Observability Stack (OTEL)                    │
│  • OpenTelemetry Collector                                    │
│  • Prometheus (metrics aggregation)                           │
│  • Grafana (dashboards and visualization)                     │
│  • Distributed tracing                                        │
└───────────────────────────────────────────────────────────────┘
              │
              ▼
┌───────────────────────────────────────────────────────────────┐
│              Kubernetes Control Plane                         │
│  • Custom Operator (CRDs for models, policies)               │
│  • KEDA autoscaler (GPU-aware scaling)                       │
│  • Service mesh (optional: Istio/Linkerd)                    │
└───────────────────────────────────────────────────────────────┘
```

## Component Details

### 1. Gateway Service

**Language:** Go  
**Protocol:** HTTP/REST, gRPC  
**Responsibilities:**
- Entry point for all client requests
- Authentication (JWT, API keys) and authorization
- Request validation against OpenAPI spec
- Protocol bridging between HTTP and internal gRPC
- Streaming token responses back to clients
- Rate limiting per tenant/user
- Request logging and correlation ID injection

**Key Design Decisions:**
- Written in Go for high throughput and low latency
- Uses `grpc-gateway` for transparent HTTP→gRPC translation
- Implements backpressure via streaming gRPC
- Stateless for horizontal scalability

### 2. Scheduler Service

**Language:** Go  
**Protocol:** gRPC (internal)  
**Responsibilities:**
- Tracking GPU availability and current load
- Assigning requests to optimal inference nodes
- Micro-batching: grouping compatible requests
- Load balancing strategies:
  - Round-robin for uniform workloads
  - Least-loaded for heterogeneous requests
  - Consistent hashing for session affinity
- Dynamic scaling triggers (communicates with KEDA)

**Scheduling Algorithm:**
```
1. Receive inference request from Gateway
2. Check model requirements (memory, compute)
3. Query available GPU nodes from registry
4. Apply placement policy:
   - Prefer nodes with model already loaded
   - Prefer nodes with KV-cache hits
   - Balance load across nodes
5. Assign request to selected node
6. Add to micro-batch queue if batching enabled
7. Return node address to Gateway
```

**Key Design Decisions:**
- Centralized scheduler (can be sharded by model family)
- Uses etcd or Kubernetes API for node discovery
- Implements exponential backoff for retries
- Supports priority queuing for latency-critical requests

### 3. Inference Engine

**Language:** Python  
**Framework:** FastAPI, vLLM, TensorRT-LLM  
**Responsibilities:**
- Loading models from storage (S3, HuggingFace Hub)
- Model compilation and optimization:
  - ONNX export → TensorRT conversion
  - Quantization (FP16, INT8, INT4)
  - Kernel fusion and graph optimization
- Serving inference requests via vLLM or TensorRT-LLM
- LoRA adapter management:
  - Hot-swapping adapters per request
  - Multi-tenant adapter caching
- Token generation and streaming
- KV-cache coordination with cache service

**Serving Backends:**
- **vLLM:** PagedAttention, continuous batching, high throughput
- **TensorRT-LLM:** Maximum performance, FP8/INT4 quantization
- **TGI (Text Generation Inference):** HuggingFace native, easy integration

**PEFT Support:**
- LoRA/QLoRA for memory-efficient fine-tuning
- Adapter hot-swapping without model reload
- Per-request adapter selection via metadata

**Optimization Pipeline:**
```
HuggingFace Model (.safetensors)
        ↓
   ONNX Export
        ↓
TensorRT Engine Build (FP16/INT8/INT4)
        ↓
   vLLM/TRT-LLM Serving
```

### 4. KV-Cache Service

**Language:** Go (orchestration), Python (integration)  
**Storage:** Redis Cluster  
**Responsibilities:**
- Caching attention key-value pairs across requests
- Enabling prefix-sharing for common prompts
- Sharding cache across multiple Redis nodes
- Eviction policy (LRU, LFU, TTL-based)
- Cross-node synchronization for multi-GPU setups

**Cache Key Format:**
```
kvcache:{model_id}:{prompt_hash}:{layer}:{position}
```

**Benefits:**
- Reduces redundant computation for repeated prompts
- Enables session continuity (conversational AI)
- Decreases time-to-first-token (TTFT)

**Sharding Strategy:**
- Consistent hashing by prompt hash
- Replica placement for high availability
- Supports RDMA for low-latency access (optional)

### 5. Kubernetes Operator

**Language:** Go  
**Framework:** Kubebuilder, controller-runtime  
**Responsibilities:**
- Managing custom resources:
  - `ModelDeployment`: Declarative model serving
  - `InferencePolicy`: Autoscaling, batching, placement rules
  - `LoRAAdapter`: Adapter lifecycle management
- Reconciliation loop for desired vs actual state
- Integration with KEDA for GPU-aware autoscaling
- Rolling updates and canary deployments

**Custom Resource Definitions (CRDs):**

```yaml
apiVersion: hydraserve.io/v1alpha1
kind: ModelDeployment
metadata:
  name: mistral-7b
spec:
  model:
    source: huggingface
    name: mistralai/Mistral-7B-v0.1
    quantization: int4
  replicas: 3
  resources:
    gpu: 1
    memory: 24Gi
  autoscaling:
    enabled: true
    minReplicas: 1
    maxReplicas: 10
    targetUtilization: 80
  adapters:
    - name: customer-support
      source: s3://adapters/customer-support-lora
```

### 6. Observability Stack

**Components:**
- **OpenTelemetry Collector:** Trace and metrics aggregation
- **Prometheus:** Time-series metrics storage
- **Grafana:** Dashboards and alerting
- **Jaeger/Tempo:** Distributed tracing visualization

**Key Metrics:**
- Latency: TTFT (time to first token), TBT (time between tokens)
- Throughput: tokens/sec, requests/sec
- GPU: utilization %, memory usage, temperature
- Cache: hit rate, eviction rate, size
- Queue: depth, wait time, batch size

**Tracing:**
```
Request Flow Trace:
  gateway.ReceiveRequest (10ms)
    → scheduler.SelectNode (5ms)
      → inference.LoadModel (500ms, cached)
        → inference.GenerateTokens (2000ms)
          → kvcache.Lookup (2ms, hit)
        → gateway.StreamResponse (2010ms)
```

## Data Flow

### Request Processing

1. **Client → Gateway:**
   - POST /v1/completions with prompt
   - Gateway validates, authenticates, assigns correlation ID

2. **Gateway → Scheduler:**
   - gRPC call: `ScheduleInference(model, resources)`
   - Scheduler returns node address

3. **Gateway → Inference Engine:**
   - gRPC call: `Generate(prompt, params, adapter)`
   - Inference engine checks KV-cache

4. **Inference Engine → KV-Cache:**
   - Lookup: `GetKVCache(prompt_hash)`
   - If miss: compute, then `SetKVCache(...)`

5. **Inference Engine → Gateway:**
   - Stream tokens via gRPC streaming response

6. **Gateway → Client:**
   - Stream tokens via HTTP SSE or gRPC stream

### Model Loading Flow

1. Operator creates `ModelDeployment` CR
2. Operator reconciler:
   - Creates Kubernetes Deployment for inference pods
   - Attaches GPU node affinity
   - Injects model config as ConfigMap
3. Inference pod starts:
   - Downloads model from HuggingFace/S3
   - Compiles TensorRT engine (if enabled)
   - Registers with scheduler
4. Scheduler adds node to available pool
5. Gateway starts routing requests to new node

## Scaling Strategies

### Horizontal Scaling
- **Trigger:** GPU utilization > 80% for 2 minutes
- **Action:** KEDA scales inference Deployment
- **Coordination:** Scheduler dynamically discovers new pods

### Vertical Scaling
- **Trigger:** Memory pressure or OOM events
- **Action:** Operator adjusts resource requests/limits
- **Tradeoff:** Requires pod restart

### Model Parallelism (Future)
- Tensor parallelism: Split layers across GPUs
- Pipeline parallelism: Different layers on different GPUs
- Requires NCCL/RDMA for inter-GPU communication

## Fault Tolerance

### Failure Scenarios

| Component | Failure Mode | Detection | Recovery |
|-----------|-------------|-----------|----------|
| Gateway | Crash | K8s liveness probe | Restart, clients reconnect |
| Scheduler | Crash | K8s liveness probe | Restart, rebuild state from etcd |
| Inference Engine | OOM, GPU error | Health check failure | Remove from pool, restart |
| KV-Cache | Redis node down | Connection timeout | Reroute to replica, cache miss |
| Operator | Crash | K8s control loop | Restart, resume reconciliation |

### Recovery Mechanisms
- **Retries:** Exponential backoff with jitter
- **Circuit Breaker:** Fail fast after N consecutive failures
- **Graceful Degradation:** Disable KV-cache on failures, continue serving
- **Health Checks:** Probes every 10s, timeout 5s

## Security

### Authentication
- API Gateway: JWT tokens or API keys
- Internal Services: mTLS (mutual TLS) between services

### Authorization
- RBAC for Kubernetes resources
- Tenant isolation via namespaces
- Model access control via operator policies

### Data Security
- Encryption in transit: TLS 1.3
- Encryption at rest: K8s secrets, encrypted storage
- Prompt privacy: No logging of sensitive inputs (optional)

## Performance Optimizations

### Inference Engine
- **Continuous Batching (vLLM):** Dynamic batching without padding
- **PagedAttention:** Efficient KV-cache memory management
- **Speculative Decoding:** Draft model + verification
- **FP8/INT4 Quantization:** 2-4x throughput increase

### Networking
- **gRPC:** Binary protocol, HTTP/2 multiplexing
- **RDMA (optional):** Zero-copy GPU-to-GPU communication
- **Connection Pooling:** Reuse TCP connections

### Caching
- **Model Weights:** Shared PVC or local SSD
- **Compiled Engines:** Persistent volume for TensorRT engines
- **KV-Cache:** Redis cluster with replication

## Future Enhancements

1. **Multi-Region Support:** Global load balancing
2. **Speculative Execution:** Run multiple inference paths
3. **Cost Optimization:** Spot instance support, preemptible VMs
4. **A/B Testing:** Canary deployments for model versions
5. **Federated Learning:** Distributed fine-tuning
6. **Edge Deployment:** Lightweight inference on edge devices

---

**Document Version:** 1.0  
**Last Updated:** 2025-10-16


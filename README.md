# 🧠 HydraServe

**Distributed, Multi-GPU Inference Platform for Large Language Models**

HydraServe is a production-grade, end-to-end distributed LLM inference system that demonstrates how to serve, scale, and monitor modern foundation models efficiently across nodes using high-performance computing (HPC) principles and parameter-efficient fine-tuning (PEFT) techniques.

## 🚀 Core Architecture

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │
       ▼
┌─────────────────────────────────────────┐
│  Gateway (Go)                           │
│  • HTTP/gRPC API                        │
│  • Authentication & Routing             │
│  • Token Streaming                      │
└─────────────┬───────────────────────────┘
              │
              ▼
┌─────────────────────────────────────────┐
│  Scheduler (Go)                         │
│  • GPU Assignment                       │
│  • Micro-batching                       │
│  • Load Balancing                       │
└─────────────┬───────────────────────────┘
              │
       ┌──────┴──────┐
       ▼             ▼
┌─────────────┐ ┌─────────────┐
│ Inference   │ │ KV-Cache    │
│ Engine (Py) │◄┤ Service     │
│ • vLLM      │ │ (Go/Python) │
│ • TensorRT  │ │ • Redis     │
│ • LoRA/     │ │ • Sharding  │
│   QLoRA     │ │ • Eviction  │
└─────────────┘ └─────────────┘
       │
       ▼
┌─────────────────────────────────────────┐
│  Observability (OpenTelemetry)          │
│  • Prometheus • Grafana • OTEL          │
└─────────────────────────────────────────┘
```

## 🔩 Design Pillars

1. **Distributed Inference Architecture** - Multi-node GPU orchestration
2. **Observability & Operational Excellence** - OTEL tracing, metrics, autoscaling
3. **Kernel & Serving Optimization** - vLLM, TensorRT-LLM, TGI with IR compilation
4. **PEFT & Quantized Serving** - LoRA hot-swap, QLoRA (int4/int8)
5. **Cloud-Native Control Plane** - Kubernetes Operator with CRDs
6. **Backend & Distributed Systems** - Go microservices with gRPC
7. **HPC-Level Scaling** - KV-cache sharding, RDMA/NCCL support

## 📁 Project Structure

```
hydra_serve/
├── services/
│   ├── gateway/          # API entry point (Go)
│   ├── scheduler/        # GPU allocation & batching (Go)
│   ├── inference/        # Model runtime (Python)
│   └── kvcache/          # Distributed cache (Go/Python)
├── operator/             # Kubernetes Operator (Go)
├── infra/
│   ├── helm/            # Kubernetes deployment charts
│   └── terraform/       # Cloud infrastructure (GKE/EKS/AKS)
├── obs/                 # Monitoring dashboards
├── proto/               # gRPC service definitions
├── scripts/             # Developer tools & benchmarks
├── ci/                  # GitHub Actions workflows
└── docs/                # Architecture & API documentation
```

## ⚙️ Tech Stack

| Layer | Technologies |
|-------|-------------|
| **Gateway** | Go, gRPC, REST |
| **Scheduler** | Go, gRPC, consistent hashing |
| **Inference** | Python, FastAPI, vLLM, TensorRT-LLM, TGI, PEFT |
| **KV-Cache** | Go/Python, Redis, distributed caching |
| **Operator** | Go, Kubebuilder, CRDs |
| **Infrastructure** | Kubernetes, Helm, Terraform, KEDA |
| **Observability** | OpenTelemetry, Prometheus, Grafana |
| **CI/CD** | GitHub Actions, Makefile |

## 🚦 Quick Start

### Prerequisites

- **Kubernetes cluster** (GKE/EKS/AKS or local with kind/minikube)
- **GPU nodes** with NVIDIA drivers and container runtime
- **Go 1.21+** (for building services and operator)
- **Python 3.10+** (for inference engine)
- **Helm 3+** (for deployment)
- **Terraform** (optional, for cloud provisioning)

### Local Development

```bash
# Build all services
make build

# Run tests
make test

# Deploy to local Kubernetes
make deploy-local

# Run observability stack
make obs-up
```

### Cloud Deployment

```bash
# Provision infrastructure (GKE example)
cd infra/terraform/gke
terraform init
terraform apply

# Deploy HydraServe
helm install hydraserve infra/helm/hydraserve \
  --namespace hydraserve \
  --create-namespace

# Access dashboard
kubectl port-forward -n hydraserve svc/grafana 3000:3000
```

## 🧪 Example Usage

```python
import requests

# Send inference request
response = requests.post(
    "http://gateway:8080/v1/completions",
    json={
        "model": "mistralai/Mistral-7B-v0.1",
        "prompt": "Explain photosynthesis in simple terms:",
        "max_tokens": 200,
        "temperature": 0.7,
        "stream": True
    },
    stream=True
)

# Stream tokens
for chunk in response.iter_content(chunk_size=None):
    print(chunk.decode(), end="", flush=True)
```

## 🎯 Key Features

### ✅ Multi-Model Support
- Mistral, LLaMA, Falcon, and any HuggingFace model
- LoRA adapter hot-swapping for multi-tenant serving
- QLoRA quantization (4-bit/8-bit) for memory efficiency

### ✅ Performance Optimization
- **vLLM** for paged attention and continuous batching
- **TensorRT-LLM** for kernel fusion and FP8/INT4 quantization
- **ONNX → TensorRT** IR compilation pipeline
- KV-cache reuse across sessions

### ✅ Production-Grade Operations
- Kubernetes Operator for declarative model management
- Horizontal autoscaling with KEDA (GPU-aware)
- Rolling updates with zero downtime
- Multi-cloud portability (GKE, EKS, AKS)

### ✅ Observability
- Distributed tracing with OpenTelemetry
- Real-time metrics (latency, throughput, GPU utilization)
- Grafana dashboards for end-to-end visibility
- Cache hit-rate monitoring

## 📊 Performance Characteristics

| Metric | Target |
|--------|--------|
| **Latency (p50)** | < 50ms time-to-first-token |
| **Latency (p99)** | < 200ms time-to-first-token |
| **Throughput** | > 1000 tokens/sec per GPU |
| **GPU Utilization** | > 85% |
| **Cache Hit Rate** | > 70% |

## 🛠️ Development

### Building Services

```bash
# Build gateway
cd services/gateway && go build -o bin/gateway ./cmd/gateway

# Build scheduler
cd services/scheduler && go build -o bin/scheduler ./cmd/scheduler

# Build inference engine
cd services/inference && pip install -r requirements.txt
```

### Running Locally

```bash
# Start Redis (for KV-cache)
docker run -d -p 6379:6379 redis:alpine

# Start services
./scripts/run-local.sh
```

### Testing

```bash
# Run unit tests
make test

# Run integration tests
make test-integration

# Run load tests
./scripts/benchmark.sh
```

## 📚 Documentation

- [Architecture Overview](docs/architecture.md)
- [API Reference](docs/api.md)
- [Deployment Guide](docs/deployment.md)
- [Operator Guide](docs/operator.md)
- [Performance Tuning](docs/performance.md)

## 🤝 Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## 📄 License

MIT License - see [LICENSE](LICENSE) for details.

---

**Built with ❤️ for high-performance distributed inference**


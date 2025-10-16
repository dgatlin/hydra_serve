# 🚀 Getting Started with HydraServe

This guide will help you get HydraServe up and running quickly.

## 📋 Prerequisites

### Required
- **Docker** (for local development)
- **Go 1.21+** (for building Go services)
- **Python 3.10+** (for inference service)
- **Redis** (for KV-cache backend)

### For Kubernetes Deployment
- **kubectl** 
- **Helm 3+**
- **Kubernetes cluster** with GPU support

### For Production
- **Terraform** (infrastructure provisioning)
- **Cloud account** (GCP/AWS/Azure)

## 🏃 Quick Start (Local Development)

### 1. Clone and Setup

```bash
git clone https://github.com/yourorg/hydra_serve.git
cd hydra_serve
```

### 2. Start Infrastructure

```bash
# Start Redis
docker run -d --name hydraserve-redis -p 6379:6379 redis:alpine
```

### 3. Run All Services

The easiest way to get started:

```bash
# Make script executable
chmod +x scripts/run-local.sh

# Run all services
./scripts/run-local.sh
```

This starts:
- ✅ Redis (KV-cache backend)
- ✅ Scheduler (port 50051)
- ✅ KV-Cache service (port 50052)
- ✅ Inference engine (port 8000)
- ✅ Gateway (HTTP: 8080, gRPC: 9090)

### 4. Test the System

```bash
# Health check
curl http://localhost:8080/health

# List models
curl http://localhost:8080/v1/models

# Generate text
curl -X POST http://localhost:8080/v1/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "test-model",
    "prompt": "Explain distributed systems:",
    "max_tokens": 100,
    "temperature": 0.7
  }'
```

## 🔧 Building from Source

### Build All Services

```bash
make build
```

### Build Individual Services

```bash
# Gateway
cd services/gateway && go build -o bin/gateway ./cmd/gateway

# Scheduler
cd services/scheduler && go build -o bin/scheduler ./cmd/scheduler

# KV-Cache
cd services/kvcache && go build -o bin/kvcache ./cmd/kvcache

# Inference (install dependencies)
cd services/inference && pip install -r requirements.txt
```

### Generate gRPC Code

```bash
cd proto
./generate.sh
```

## 🐳 Docker Deployment

### Build Images

```bash
make docker-build
```

Or build individually:

```bash
docker build -t hydraserve-gateway services/gateway
docker build -t hydraserve-scheduler services/scheduler
docker build -t hydraserve-inference services/inference
docker build -t hydraserve-kvcache services/kvcache
```

### Run with Docker Compose

Create `docker-compose.yml`:

```yaml
version: '3.8'
services:
  redis:
    image: redis:alpine
    ports: ["6379:6379"]
  
  scheduler:
    image: hydraserve-scheduler
    ports: ["50051:50051"]
  
  kvcache:
    image: hydraserve-kvcache
    environment:
      - REDIS_ADDRESS=redis:6379
    ports: ["50052:50052"]
  
  inference:
    image: hydraserve-inference
    environment:
      - SCHEDULER_ADDRESS=scheduler:50051
      - KVCACHE_ADDRESS=kvcache:50052
      - MODEL_NAME=mock
    ports: ["8000:8000"]
  
  gateway:
    image: hydraserve-gateway
    environment:
      - SCHEDULER_ADDRESS=scheduler:50051
    ports: ["8080:8080", "9090:9090"]
```

```bash
docker-compose up -d
```

## ☸️ Kubernetes Deployment

### 1. Provision Infrastructure (GKE Example)

```bash
cd infra/terraform/gke

# Configure
cat > terraform.tfvars <<EOF
project_id   = "my-gcp-project"
region       = "us-central1"
cluster_name = "hydraserve"
EOF

# Deploy
terraform init
terraform apply
```

### 2. Configure kubectl

```bash
gcloud container clusters get-credentials hydraserve \
    --region us-central1 \
    --project my-gcp-project
```

### 3. Install GPU Drivers

```bash
kubectl apply -f https://raw.githubusercontent.com/GoogleCloudPlatform/container-engine-accelerators/master/nvidia-driver-installer/cos/daemonset-preloaded.yaml
```

### 4. Deploy HydraServe with Helm

```bash
# Install
helm install hydraserve infra/helm/hydraserve \
    --namespace hydraserve \
    --create-namespace \
    --set gateway.replicaCount=3 \
    --set inference.model.name=mistralai/Mistral-7B-v0.1

# Check status
kubectl get pods -n hydraserve

# Access gateway
kubectl port-forward -n hydraserve svc/gateway 8080:8080
```

### 5. Deploy a Model (Using Operator)

```bash
kubectl apply -f - <<EOF
apiVersion: hydraserve.io/v1alpha1
kind: ModelDeployment
metadata:
  name: mistral-7b
  namespace: hydraserve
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
EOF
```

## 📊 Observability

### Start Observability Stack

```bash
cd obs
docker-compose up -d
```

Access:
- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (admin/admin)
- **Jaeger**: http://localhost:16686

### View Metrics

```bash
# Gateway metrics
curl http://localhost:8080/metrics

# Scheduler metrics
curl http://localhost:2112/metrics

# Inference metrics
curl http://localhost:8000/v1/metrics
```

## 🧪 Testing

### Unit Tests

```bash
make test
```

### Integration Tests

```bash
./scripts/integration-test.sh
```

### Load Testing

```bash
./scripts/benchmark.sh
```

## 📝 Configuration

### Environment Variables

Each service can be configured via environment variables:

**Gateway:**
```bash
export HTTP_PORT=8080
export GRPC_PORT=9090
export SCHEDULER_ADDRESS=localhost:50051
export JWT_SECRET=your-secret
```

**Scheduler:**
```bash
export GRPC_PORT=50051
export SCHEDULING_STRATEGY=least_loaded
```

**Inference:**
```bash
export PORT=8000
export BACKEND=vllm
export MODEL_NAME=mistralai/Mistral-7B-v0.1
export ENABLE_LORA=true
export GPU_MEMORY_UTILIZATION=0.9
```

**KV-Cache:**
```bash
export GRPC_PORT=50052
export REDIS_ADDRESS=localhost:6379
```

### Configuration Files

Alternatively, use YAML config files:

```bash
export CONFIG_FILE=/path/to/config.yaml
```

## 🎯 Next Steps

1. **Load a Real Model**: Replace mock mode with actual model
   ```bash
   export MODEL_NAME=mistralai/Mistral-7B-v0.1
   ```

2. **Add LoRA Adapters**: Train and load custom adapters
   ```bash
   curl -X POST http://localhost:8000/v1/adapters/load \
     -d '{"model_name":"mistral","adapter_name":"my-adapter","adapter_path":"./adapter"}'
   ```

3. **Scale Up**: Deploy to Kubernetes with autoscaling

4. **Monitor**: Set up Grafana dashboards

5. **Secure**: Enable authentication and TLS

## 🐛 Troubleshooting

### Services Won't Start

```bash
# Check if ports are in use
lsof -i :8080
lsof -i :50051

# Check Redis
redis-cli ping
```

### GPU Not Detected

```bash
# Check NVIDIA drivers
nvidia-smi

# Check in container
docker run --gpus all nvidia/cuda:12.1.0-base nvidia-smi
```

### Out of Memory

```bash
# Reduce GPU memory utilization
export GPU_MEMORY_UTILIZATION=0.7

# Use smaller batch size
export MAX_NUM_SEQS=128

# Enable quantization
export QUANTIZATION=int8
```

## 📚 Documentation

- [Architecture](docs/architecture.md)
- [API Reference](docs/api.md)
- [Operator Guide](operator/README.md)
- [Terraform Guide](infra/terraform/gke/README.md)

## 💬 Support

- **Issues**: GitHub Issues
- **Discussions**: GitHub Discussions
- **Slack**: [Join our Slack](#)

## 🎉 Success!

You now have HydraServe running! Try:

```bash
# Generate text
curl -X POST http://localhost:8080/v1/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "test-model",
    "prompt": "Write a haiku about distributed systems:",
    "max_tokens": 50
  }'
```

Happy serving! 🚀


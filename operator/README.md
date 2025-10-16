# HydraServe Kubernetes Operator

Kubernetes operator for managing model deployments declaratively.

## Custom Resource Definitions (CRDs)

### ModelDeployment

Declaratively deploy LLM models:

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
      scale: 1.0
```

### InferencePolicy

Define scheduling and routing policies:

```yaml
apiVersion: hydraserve.io/v1alpha1
kind: InferencePolicy
metadata:
  name: high-priority
spec:
  strategy: least_loaded
  priority: 100
  batchSize: 32
  timeout: 30s
```

## Installation

```bash
# Install CRDs
kubectl apply -f config/crd/

# Deploy operator
kubectl apply -f config/manager/
```

## Building

```bash
# Generate CRDs and code
make generate
make manifests

# Build operator
make build

# Build Docker image
make docker-build
```

## Development

```bash
# Run locally (requires kubeconfig)
make run

# Install CRDs
make install

# Deploy to cluster
make deploy
```

## Architecture

The operator watches ModelDeployment resources and:
1. Creates Deployment for inference pods
2. Creates Service for load balancing
3. Registers nodes with scheduler
4. Manages autoscaling via KEDA
5. Handles rolling updates

## Features

- ✅ Declarative model management
- ✅ Autoscaling based on GPU utilization
- ✅ Rolling updates with zero downtime
- ✅ LoRA adapter management
- ✅ Multi-model deployments
- ✅ Resource quotas and limits


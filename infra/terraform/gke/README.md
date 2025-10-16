# HydraServe GKE Infrastructure

Terraform configuration for deploying HydraServe on Google Kubernetes Engine (GKE).

## Features

- **GKE Cluster** with Workload Identity
- **CPU Node Pool** for control plane services
- **GPU Node Pool** for inference workloads (NVIDIA T4/V100/A100)
- **VPC Network** with custom subnets
- **Cloud Storage** for models and adapters
- **Autoscaling** for both CPU and GPU nodes

## Prerequisites

- Terraform >= 1.0
- Google Cloud SDK
- GCP Project with billing enabled
- IAM permissions for GKE, Compute, and Storage

## Usage

### 1. Initialize Terraform

```bash
cd infra/terraform/gke
terraform init
```

### 2. Configure Variables

Create `terraform.tfvars`:

```hcl
project_id   = "my-gcp-project"
region       = "us-central1"
cluster_name = "hydraserve-prod"
environment  = "prod"

# CPU nodes
cpu_node_min  = 2
cpu_node_max  = 10
cpu_machine_type = "n2-standard-4"

# GPU nodes
gpu_node_min  = 1
gpu_node_max  = 10
gpu_machine_type = "n1-standard-8"
gpu_type = "nvidia-tesla-t4"
gpu_count_per_node = 1
```

### 3. Plan and Apply

```bash
# Preview changes
terraform plan

# Apply infrastructure
terraform apply
```

### 4. Configure kubectl

```bash
gcloud container clusters get-credentials hydraserve-prod \
    --region us-central1 \
    --project my-gcp-project
```

### 5. Install GPU Drivers

```bash
kubectl apply -f https://raw.githubusercontent.com/GoogleCloudPlatform/container-engine-accelerators/master/nvidia-driver-installer/cos/daemonset-preloaded.yaml
```

### 6. Deploy HydraServe

```bash
cd ../../../  # Back to root
helm install hydraserve infra/helm/hydraserve \
    --namespace hydraserve \
    --create-namespace
```

## Node Pools

### CPU Pool
- **Purpose**: Gateway, Scheduler, KV-Cache, Redis
- **Machine Type**: n2-standard-4 (4 vCPU, 16 GB RAM)
- **Autoscaling**: 2-10 nodes

### GPU Pool
- **Purpose**: Inference engines
- **Machine Type**: n1-standard-8 (8 vCPU, 30 GB RAM)
- **GPU**: 1x NVIDIA T4 per node
- **Autoscaling**: 1-10 nodes
- **Taints**: `nvidia.com/gpu=present:NoSchedule`

## Cost Optimization

### Development
```hcl
cpu_node_min = 1
cpu_node_max = 3
gpu_node_min = 0
gpu_node_max = 2
gpu_type = "nvidia-tesla-t4"
```

### Production
```hcl
cpu_node_min = 3
cpu_node_max = 20
gpu_node_min = 2
gpu_node_max = 20
gpu_type = "nvidia-a100-80gb"
```

## Storage

### Models Bucket
- Stores base models downloaded from HuggingFace
- Versioning enabled
- Access via Workload Identity

### Adapters Bucket
- Stores LoRA/QLoRA adapters
- Organized by tenant/use-case

## Networking

- **VPC**: Custom VPC with /16 subnet
- **Pods**: 10.2.0.0/16
- **Services**: 10.1.0.0/16
- **Firewall**: Internal traffic allowed

## Clean Up

```bash
terraform destroy
```

## Multi-Region Deployment

For multi-region:

```bash
# US
terraform workspace new us
terraform apply -var-file=us.tfvars

# EU
terraform workspace new eu
terraform apply -var-file=eu.tfvars

# Asia
terraform workspace new asia
terraform apply -var-file=asia.tfvars
```

## Monitoring

After deployment, access:
- **GKE Dashboard**: Google Cloud Console
- **Grafana**: Port-forward or Ingress
- **Prometheus**: ClusterIP service

```bash
kubectl port-forward -n hydraserve svc/grafana 3000:3000
```


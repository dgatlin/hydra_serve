# Inference Service

The Inference service is the core engine that runs LLM models and generates text.

## Features

- **vLLM Integration** - High-performance inference with PagedAttention
- **LoRA Support** - Hot-swappable LoRA adapters for multi-tenant serving
- **QLoRA** - 4-bit/8-bit quantization for memory efficiency
- **Streaming** - Token-by-token streaming responses
- **Batching** - Efficient continuous batching
- **KV-Cache** - Distributed cache integration
- **Model Management** - Load/unload models dynamically

## Supported Backends

- **vLLM** - PagedAttention, continuous batching (default)
- **TensorRT-LLM** - Maximum performance with kernel fusion (coming soon)
- **TGI** - HuggingFace Text Generation Inference (coming soon)

## Configuration

### Environment Variables

```bash
export PORT=8000
export BACKEND=vllm
export MODEL_NAME=mistralai/Mistral-7B-v0.1
export QUANTIZATION=fp16
export ENABLE_LORA=true
export TENSOR_PARALLEL_SIZE=1
export GPU_MEMORY_UTILIZATION=0.9
export MAX_NUM_SEQS=256
```

### Configuration File

Create `.env`:

```bash
# Server
PORT=8000
DEBUG=false
LOG_LEVEL=INFO

# Backend
BACKEND=vllm
MODEL_NAME=mistralai/Mistral-7B-v0.1

# Quantization
QUANTIZATION=fp16
LOAD_IN_8BIT=false
LOAD_IN_4BIT=false

# PEFT
ENABLE_LORA=true
LORA_CACHE_SIZE=10

# vLLM
TENSOR_PARALLEL_SIZE=1
MAX_MODEL_LEN=4096
GPU_MEMORY_UTILIZATION=0.9
MAX_NUM_SEQS=256

# Services
SCHEDULER_ADDRESS=scheduler:50051
KVCACHE_ADDRESS=kvcache:50052
REDIS_URL=redis://redis:6379

# Telemetry
TELEMETRY_ENABLED=true
OTLP_ENDPOINT=otel-collector:4317
SERVICE_NAME=hydraserve-inference
```

## Installation

```bash
pip install -r requirements.txt
```

## Running

### Development

```bash
python main.py
```

### Production (Uvicorn)

```bash
uvicorn main:app --host 0.0.0.0 --port 8000 --workers 1
```

### Docker

```bash
docker build -t hydraserve-inference .
docker run --gpus all -p 8000:8000 \
    -e MODEL_NAME=mistralai/Mistral-7B-v0.1 \
    hydraserve-inference
```

## API Endpoints

### Generate Text

```bash
POST /v1/generate
{
  "model": "mistralai/Mistral-7B-v0.1",
  "prompt": "Explain quantum computing:",
  "max_tokens": 100,
  "temperature": 0.7,
  "stream": true
}
```

### Chat Completion

```bash
POST /v1/chat
{
  "model": "mistralai/Mistral-7B-v0.1",
  "messages": [
    {"role": "user", "content": "Hello!"}
  ],
  "max_tokens": 100
}
```

### Load Model

```bash
POST /v1/models/load
{
  "model_name": "mistralai/Mistral-7B-v0.1",
  "quantization": "fp16"
}
```

### Load LoRA Adapter

```bash
POST /v1/adapters/load
{
  "model_name": "mistralai/Mistral-7B-v0.1",
  "adapter_name": "customer-support",
  "adapter_path": "s3://adapters/customer-support-lora"
}
```

### List Models

```bash
GET /v1/models
```

### Get Metrics

```bash
GET /v1/metrics
```

## LoRA/QLoRA Usage

### Training LoRA Adapter

```python
from peft import LoraConfig, get_peft_model
from transformers import AutoModelForCausalLM

model = AutoModelForCausalLM.from_pretrained("mistralai/Mistral-7B-v0.1")

lora_config = LoraConfig(
    r=16,
    lora_alpha=32,
    target_modules=["q_proj", "v_proj"],
    lora_dropout=0.05,
    bias="none",
    task_type="CAUSAL_LM"
)

model = get_peft_model(model, lora_config)
# Train model...
model.save_pretrained("./my-lora-adapter")
```

### Using Adapter in HydraServe

```bash
curl -X POST http://localhost:8000/v1/adapters/load \
  -H "Content-Type: application/json" \
  -d '{
    "model_name": "mistralai/Mistral-7B-v0.1",
    "adapter_name": "my-adapter",
    "adapter_path": "./my-lora-adapter"
  }'

curl -X POST http://localhost:8000/v1/generate \
  -H "Content-Type: application/json" \
  -d '{
    "model": "mistralai/Mistral-7B-v0.1",
    "prompt": "Customer query: How do I reset my password?",
    "adapter": "my-adapter"
  }'
```

## Performance Tuning

### GPU Memory

```bash
# Use 90% of GPU memory
export GPU_MEMORY_UTILIZATION=0.9

# Reduce max context length
export MAX_MODEL_LEN=2048
```

### Throughput

```bash
# Increase batch size
export MAX_NUM_SEQS=512

# Use tensor parallelism (multiple GPUs)
export TENSOR_PARALLEL_SIZE=2
```

### Quantization

```bash
# INT8 quantization
export QUANTIZATION=int8
export LOAD_IN_8BIT=true

# INT4 quantization (QLoRA)
export QUANTIZATION=int4
export LOAD_IN_4BIT=true
```

## Testing

```bash
pytest tests/ -v
```

## Architecture

```
FastAPI App
    ↓
InferenceEngine
    ↓
VLLMBackend / TensorRTBackend / TGIBackend
    ↓
Model + LoRA Adapter
    ↓
Token Generation
    ↓
Stream to Client
```

## Troubleshooting

### CUDA OOM

- Reduce `GPU_MEMORY_UTILIZATION`
- Reduce `MAX_MODEL_LEN`
- Reduce `MAX_NUM_SEQS`
- Enable quantization

### Slow Inference

- Increase `GPU_MEMORY_UTILIZATION`
- Use tensor parallelism
- Enable continuous batching
- Check GPU utilization with `nvidia-smi`

### Import Errors

```bash
pip install --upgrade vllm transformers torch
```


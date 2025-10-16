# Gateway Service

The Gateway service is the entry point for all client requests to HydraServe. It provides HTTP REST and gRPC APIs for inference requests.

## Features

- **REST API** - OpenAI-compatible API endpoints
- **gRPC API** - High-performance binary protocol
- **Authentication** - JWT and API key support
- **Rate Limiting** - Per-user request throttling
- **Request Routing** - Forwards requests to scheduler
- **Token Streaming** - Real-time streaming responses
- **Observability** - OpenTelemetry tracing and Prometheus metrics

## Configuration

Configuration can be provided via YAML file or environment variables.

### Environment Variables

```bash
export HTTP_PORT=8080
export GRPC_PORT=9090
export SCHEDULER_ADDRESS=scheduler:50051
export JWT_SECRET=your-secret-key
export OTLP_ENDPOINT=otel-collector:4317
```

### Config File

```yaml
http_port: 8080
grpc_port: 9090
log_level: info

scheduler:
  address: scheduler:50051
  timeout: 30s

auth:
  enabled: true
  jwt_secret: your-secret-key
  jwt_issuer: hydraserve
  api_key_header: X-API-Key

rate_limit:
  enabled: true
  requests_per_minute: 100
  burst_size: 20

telemetry:
  enabled: true
  otlp_endpoint: otel-collector:4317
  service_name: hydraserve-gateway
  sample_rate: 1.0
  metrics_port: 2112
```

## Building

```bash
go build -o bin/gateway ./cmd/gateway
```

## Running

```bash
./bin/gateway
```

## Docker

```bash
docker build -t hydraserve-gateway .
docker run -p 8080:8080 -p 9090:9090 hydraserve-gateway
```

## API Endpoints

### Health Check
```
GET /health
GET /ready
```

### Metrics
```
GET /metrics
```

### Completions
```
POST /v1/completions
{
  "model": "mistralai/Mistral-7B-v0.1",
  "prompt": "Explain photosynthesis:",
  "max_tokens": 100,
  "temperature": 0.7,
  "stream": true
}
```

### Chat Completions
```
POST /v1/chat/completions
{
  "model": "mistralai/Mistral-7B-v0.1",
  "messages": [
    {"role": "user", "content": "Hello!"}
  ],
  "max_tokens": 100
}
```

### List Models
```
GET /v1/models
```

### Get Model
```
GET /v1/models/{model_id}
```

## Testing

```bash
go test ./... -v
```

## Architecture

```
Client Request
      ↓
[HTTP/gRPC Server]
      ↓
[Authentication]
      ↓
[Rate Limiting]
      ↓
[Request Validation]
      ↓
[Scheduler Client] → Scheduler Service
      ↓
[Inference Client] → Inference Engine
      ↓
[Response Streaming]
      ↓
Client Response
```


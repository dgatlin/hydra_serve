# KV-Cache Service

Distributed cache service for storing and retrieving attention key-value states across inference sessions.

## Features

- **Redis Backend** - Fast, distributed caching
- **Compression** - Automatic compression of cache entries
- **Sharding** - Consistent hashing for distributed cache
- **Eviction** - LRU/LFU/TTL-based policies
- **Metrics** - Hit rate, size, performance tracking

## Configuration

```bash
export REDIS_ADDRESS=redis:6379
export REDIS_PASSWORD=secret
export GRPC_PORT=50052
```

## Building

```bash
go build -o bin/kvcache ./cmd/kvcache
```

## Running

```bash
./bin/kvcache
```

## Architecture

The KV-cache service uses Redis for distributed storage with:
- Consistent hashing for key distribution
- Compression for space efficiency
- TTL-based expiration
- Prometheus metrics


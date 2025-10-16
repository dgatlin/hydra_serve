# HydraServe Protocol Buffers

This directory contains the gRPC service definitions for HydraServe.

## Files

- `common.proto` - Shared types and messages
- `gateway.proto` - Client-facing Gateway API
- `scheduler.proto` - Internal scheduling service
- `inference.proto` - Inference engine interface
- `kvcache.proto` - Distributed KV-cache service

## Generate Code

```bash
./generate.sh
```

This will generate:
- Go code in `gen/go/`
- Python code in `gen/python/`

## Dependencies

**Go:**
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

**Python:**
```bash
pip install grpcio-tools
```


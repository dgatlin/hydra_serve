#!/bin/bash

# Script to generate gRPC code from proto files
# Generates Go and Python code

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROTO_DIR="$SCRIPT_DIR"
GO_OUT_DIR="$SCRIPT_DIR/gen/go"
PYTHON_OUT_DIR="$SCRIPT_DIR/gen/python"

echo "🔨 Generating gRPC code from proto files..."

# Create output directories
mkdir -p "$GO_OUT_DIR"
mkdir -p "$PYTHON_OUT_DIR"

# Check for required tools
if ! command -v protoc &> /dev/null; then
    echo "❌ protoc not found. Please install Protocol Buffers compiler."
    echo "   macOS: brew install protobuf"
    echo "   Linux: apt-get install protobuf-compiler"
    exit 1
fi

if ! command -v protoc-gen-go &> /dev/null; then
    echo "❌ protoc-gen-go not found. Installing..."
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
fi

if ! command -v protoc-gen-go-grpc &> /dev/null; then
    echo "❌ protoc-gen-go-grpc not found. Installing..."
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
fi

# Generate Go code
echo "📦 Generating Go code..."
protoc \
    --proto_path="$PROTO_DIR" \
    --go_out="$GO_OUT_DIR" \
    --go_opt=paths=source_relative \
    --go-grpc_out="$GO_OUT_DIR" \
    --go-grpc_opt=paths=source_relative \
    "$PROTO_DIR"/*.proto

echo "✅ Go code generated at: $GO_OUT_DIR"

# Generate Python code
echo "📦 Generating Python code..."
python -m grpc_tools.protoc \
    --proto_path="$PROTO_DIR" \
    --python_out="$PYTHON_OUT_DIR" \
    --grpc_python_out="$PYTHON_OUT_DIR" \
    "$PROTO_DIR"/*.proto 2>/dev/null || {
    echo "⚠️  Python grpc_tools not found. Install with:"
    echo "   pip install grpcio-tools"
    echo "   Skipping Python generation..."
}

if [ -d "$PYTHON_OUT_DIR" ] && [ "$(ls -A $PYTHON_OUT_DIR)" ]; then
    echo "✅ Python code generated at: $PYTHON_OUT_DIR"
    # Create __init__.py for Python package
    touch "$PYTHON_OUT_DIR/__init__.py"
fi

echo "🎉 Code generation complete!"
echo ""
echo "To use generated code:"
echo "  Go:     import \"github.com/hydraserve/proto/gen/go/...\""
echo "  Python: from proto.gen.python import *_pb2, *_pb2_grpc"


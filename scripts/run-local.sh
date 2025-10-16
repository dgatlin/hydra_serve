#!/bin/bash

# Script to run HydraServe locally for development

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"

echo "🚀 Starting HydraServe local development environment..."

# Check if Redis is running
if ! command -v redis-cli &> /dev/null || ! redis-cli ping &> /dev/null; then
    echo "⚠️  Redis not running. Starting Redis with Docker..."
    docker run -d --name hydraserve-redis -p 6379:6379 redis:alpine
    sleep 2
fi

# Start scheduler
echo "📊 Starting Scheduler..."
cd "$ROOT_DIR/services/scheduler"
go run cmd/scheduler/main.go &
SCHEDULER_PID=$!

sleep 2

# Start KV-cache
echo "💾 Starting KV-Cache..."
cd "$ROOT_DIR/services/kvcache"
go run cmd/kvcache/main.go &
KVCACHE_PID=$!

sleep 2

# Start inference engine
echo "🧠 Starting Inference Engine..."
cd "$ROOT_DIR/services/inference"
export MODEL_NAME="mock"  # Use mock mode for local dev
export TELEMETRY_ENABLED=false
python main.py &
INFERENCE_PID=$!

sleep 3

# Start gateway
echo "🌐 Starting Gateway..."
cd "$ROOT_DIR/services/gateway"
export SCHEDULER_ADDRESS="localhost:50051"
go run cmd/gateway/main.go &
GATEWAY_PID=$!

sleep 2

echo "✅ HydraServe is running!"
echo ""
echo "📍 Endpoints:"
echo "   Gateway HTTP: http://localhost:8080"
echo "   Gateway gRPC: localhost:9090"
echo "   Health: http://localhost:8080/health"
echo ""
echo "📖 Try it:"
echo '   curl -X POST http://localhost:8080/v1/completions \'
echo '     -H "Content-Type: application/json" \'
echo '     -d '"'"'{"model":"test","prompt":"Hello!","max_tokens":50}'"'"
echo ""
echo "🛑 Press Ctrl+C to stop all services"

# Cleanup function
cleanup() {
    echo ""
    echo "🛑 Stopping services..."
    kill $GATEWAY_PID $INFERENCE_PID $KVCACHE_PID $SCHEDULER_PID 2>/dev/null
    echo "✅ All services stopped"
    exit 0
}

trap cleanup SIGINT SIGTERM

# Wait for Ctrl+C
wait


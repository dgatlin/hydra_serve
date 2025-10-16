#!/bin/bash

# Benchmark script for HydraServe

set -e

GATEWAY_URL="${GATEWAY_URL:-http://localhost:8080}"
MODEL="${MODEL:-mistralai/Mistral-7B-v0.1}"
CONCURRENT_REQUESTS="${CONCURRENT_REQUESTS:-10}"
TOTAL_REQUESTS="${TOTAL_REQUESTS:-100}"

echo "🔥 HydraServe Benchmark"
echo "======================"
echo "Gateway: $GATEWAY_URL"
echo "Model: $MODEL"
echo "Concurrent: $CONCURRENT_REQUESTS"
echo "Total: $TOTAL_REQUESTS"
echo ""

# Check if hey is installed
if ! command -v hey &> /dev/null; then
    echo "⚠️  'hey' not found. Installing..."
    go install github.com/rakyll/hey@latest
fi

# Create request payload
cat > /tmp/benchmark_payload.json <<EOF
{
  "model": "$MODEL",
  "prompt": "Explain the concept of distributed systems in simple terms:",
  "max_tokens": 100,
  "temperature": 0.7,
  "stream": false
}
EOF

echo "🚀 Starting benchmark..."
echo ""

# Run benchmark
hey -n $TOTAL_REQUESTS \
    -c $CONCURRENT_REQUESTS \
    -m POST \
    -H "Content-Type: application/json" \
    -D /tmp/benchmark_payload.json \
    "$GATEWAY_URL/v1/completions"

# Cleanup
rm /tmp/benchmark_payload.json

echo ""
echo "✅ Benchmark complete!"


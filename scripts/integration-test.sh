#!/bin/bash

# Integration tests for HydraServe

set -e

GATEWAY_URL="${GATEWAY_URL:-http://localhost:8080}"

echo "🧪 Running HydraServe Integration Tests"
echo "======================================"

# Test 1: Health check
echo "Test 1: Health check..."
response=$(curl -s "$GATEWAY_URL/health")
if echo "$response" | grep -q "healthy"; then
    echo "✅ Health check passed"
else
    echo "❌ Health check failed"
    exit 1
fi

# Test 2: List models
echo "Test 2: List models..."
response=$(curl -s "$GATEWAY_URL/v1/models")
if [ $? -eq 0 ]; then
    echo "✅ List models passed"
else
    echo "❌ List models failed"
    exit 1
fi

# Test 3: Generate completion
echo "Test 3: Generate completion..."
response=$(curl -s -X POST "$GATEWAY_URL/v1/completions" \
    -H "Content-Type: application/json" \
    -d '{
        "model": "test-model",
        "prompt": "Hello, world!",
        "max_tokens": 50,
        "stream": false
    }')

if echo "$response" | grep -q "object"; then
    echo "✅ Generation passed"
else
    echo "❌ Generation failed"
    exit 1
fi

echo ""
echo "✅ All integration tests passed!"


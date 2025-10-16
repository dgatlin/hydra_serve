#!/bin/bash

# Integration test runner for HydraServe

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

echo "🧪 HydraServe Integration Test Suite"
echo "====================================="

# Check dependencies
if ! command -v docker-compose &> /dev/null; then
    echo "❌ docker-compose not found. Please install docker-compose."
    exit 1
fi

if ! command -v python3 &> /dev/null; then
    echo "❌ python3 not found. Please install Python 3."
    exit 1
fi

# Install Python dependencies
echo "📦 Installing test dependencies..."
pip3 install -q pytest requests || {
    echo "⚠️  Failed to install dependencies, trying with --user"
    pip3 install --user -q pytest requests
}

# Start services
echo "🚀 Starting services..."
docker-compose -f docker-compose.test.yaml up -d

# Wait for services
echo "⏳ Waiting for services to be healthy..."
sleep 5

# Run tests
echo "🧪 Running integration tests..."
python3 -m pytest test_end_to_end.py -v --tb=short

TEST_EXIT_CODE=$?

# Cleanup
echo "🧹 Cleaning up..."
docker-compose -f docker-compose.test.yaml down -v

if [ $TEST_EXIT_CODE -eq 0 ]; then
    echo "✅ All integration tests passed!"
    exit 0
else
    echo "❌ Integration tests failed!"
    exit $TEST_EXIT_CODE
fi


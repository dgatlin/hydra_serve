#!/bin/bash

# Master test runner for all HydraServe unit tests

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

echo "🧪 HydraServe Unit Test Suite"
echo "============================="
echo ""

FAILED=0
PASSED=0

# Function to run tests and track results
run_test() {
    local name=$1
    local command=$2
    
    echo "Testing $name..."
    if eval "$command"; then
        echo "✅ $name passed"
        ((PASSED++))
    else
        echo "❌ $name failed"
        ((FAILED++))
    fi
    echo ""
}

# Gateway Tests (Go)
echo "📦 Gateway Service Tests"
echo "------------------------"
if command -v go &> /dev/null; then
    run_test "Gateway Config" "cd $SCRIPT_DIR/../services/gateway/internal/config && go test -run TestLoad -v"
    run_test "Gateway Auth" "cd $SCRIPT_DIR/../services/gateway/internal/middleware && go test -run TestHTTPAuth -v"
    run_test "Gateway Rate Limit" "cd $SCRIPT_DIR/../services/gateway/internal/middleware && go test -run TestRateLimit -v"
    run_test "Gateway Logging" "cd $SCRIPT_DIR/../services/gateway/internal/middleware && go test -run TestLogging -v"
    run_test "Gateway Tracing" "cd $SCRIPT_DIR/../services/gateway/internal/middleware && go test -run TestTracing -v"
    run_test "Gateway Service" "cd $SCRIPT_DIR/../services/gateway/internal/service && go test -run TestGateway -v"
    run_test "Gateway Telemetry" "cd $SCRIPT_DIR/../services/gateway/pkg/telemetry && go test -run TestInitTracer -v"
else
    echo "⚠️  Go not found, skipping Go tests"
    echo "   Install with: brew install go"
    ((FAILED++))
fi

# Scheduler Tests (Go)
echo "📊 Scheduler Service Tests"
echo "---------------------------"
if command -v go &> /dev/null; then
    run_test "Scheduler Registry" "cd $SCRIPT_DIR/../services/scheduler/internal/registry && go test -run TestRegistry -v"
    run_test "Scheduler Allocator" "cd $SCRIPT_DIR/../services/scheduler/internal/allocator && go test -run TestAllocator -v"
    run_test "Scheduler Batcher" "cd $SCRIPT_DIR/../services/scheduler/internal/batcher && go test -run TestBatcher -v"
    run_test "Scheduler Config" "cd $SCRIPT_DIR/../services/scheduler/internal/config && go test -run TestLoad -v"
else
    echo "⚠️  Go not found, skipping Scheduler tests"
    ((FAILED++))
fi

# KV-Cache Tests (Go)
echo "💾 KV-Cache Service Tests"
echo "-------------------------"
if command -v go &> /dev/null; then
    run_test "KVCache Cache" "cd $SCRIPT_DIR/../services/kvcache/internal/cache && go test -run TestCache -v"
    run_test "KVCache Config" "cd $SCRIPT_DIR/../services/kvcache/internal/config && go test -run TestLoad -v"
else
    echo "⚠️  Go not found, skipping KV-Cache tests"
    ((FAILED++))
fi

# Inference Tests (Python)
echo "🧠 Inference Service Tests"
echo "---------------------------"

# Check if pytest is available
if command -v pytest &> /dev/null; then
    # Activate virtual environment if it exists
    if [ -f "$SCRIPT_DIR/../../venv/bin/activate" ]; then
        source "$SCRIPT_DIR/../../venv/bin/activate"
    fi
    run_test "Inference Config" "cd $SCRIPT_DIR/unit/inference && PYTHONPATH=$SCRIPT_DIR/../../services/inference:$PYTHONPATH pytest test_config.py -v"
    run_test "Inference Models" "cd $SCRIPT_DIR/unit/inference && PYTHONPATH=$SCRIPT_DIR/../../services/inference:$PYTHONPATH pytest test_models.py -v"
    run_test "Inference Router" "cd $SCRIPT_DIR/unit/inference && PYTHONPATH=$SCRIPT_DIR/../../services/inference:$PYTHONPATH pytest test_router.py -v"
    run_test "Inference Engine" "cd $SCRIPT_DIR/unit/inference && PYTHONPATH=$SCRIPT_DIR/../../services/inference:$PYTHONPATH pytest test_engine.py -v"
else
    echo "⚠️  pytest not found, skipping Python tests"
    echo "   Install with: pip install pytest"
    ((FAILED++))
fi

# Summary
echo ""
echo "==============================="
echo "📊 Test Summary"
echo "==============================="
echo "✅ Passed: $PASSED"
echo "❌ Failed: $FAILED"
echo "==============================="

if [ $FAILED -eq 0 ]; then
    echo "🎉 All tests passed!"
    exit 0
else
    echo "💥 Some tests failed"
    exit 1
fi

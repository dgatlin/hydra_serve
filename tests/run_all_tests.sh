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
run_test "Gateway Config" "cd $SCRIPT_DIR/unit/gateway && go test -run TestLoad -v"
run_test "Gateway Auth" "cd $SCRIPT_DIR/unit/gateway && go test -run TestHTTPAuth -v"
run_test "Gateway Rate Limit" "cd $SCRIPT_DIR/unit/gateway && go test -run TestRateLimit -v"
run_test "Gateway Logging" "cd $SCRIPT_DIR/unit/gateway && go test -run TestLogging -v"
run_test "Gateway Tracing" "cd $SCRIPT_DIR/unit/gateway && go test -run TestTracing -v"
run_test "Gateway Service" "cd $SCRIPT_DIR/unit/gateway && go test -run TestGateway -v"
run_test "Gateway Telemetry" "cd $SCRIPT_DIR/unit/gateway && go test -run TestInitTracer -v"

# Scheduler Tests (Go)
echo "📊 Scheduler Service Tests"
echo "---------------------------"
run_test "Scheduler Registry" "cd $SCRIPT_DIR/unit/scheduler && go test -run TestRegistry -v"
run_test "Scheduler Allocator" "cd $SCRIPT_DIR/unit/scheduler && go test -run TestAllocator -v"
run_test "Scheduler Batcher" "cd $SCRIPT_DIR/unit/scheduler && go test -run TestBatcher -v"
run_test "Scheduler Config" "cd $SCRIPT_DIR/unit/scheduler && go test -run TestLoad -v"

# KV-Cache Tests (Go)
echo "💾 KV-Cache Service Tests"
echo "-------------------------"
run_test "KVCache Cache" "cd $SCRIPT_DIR/unit/kvcache && go test -run TestCache -v"
run_test "KVCache Config" "cd $SCRIPT_DIR/unit/kvcache && go test -run TestLoad -v"

# Inference Tests (Python)
echo "🧠 Inference Service Tests"
echo "---------------------------"

# Check if pytest is available
if command -v pytest &> /dev/null; then
    run_test "Inference Config" "cd $SCRIPT_DIR/unit/inference && pytest test_config.py -v"
    run_test "Inference Models" "cd $SCRIPT_DIR/unit/inference && pytest test_models.py -v"
    run_test "Inference Router" "cd $SCRIPT_DIR/unit/inference && pytest test_router.py -v"
    run_test "Inference Engine" "cd $SCRIPT_DIR/unit/inference && pytest test_engine.py -v"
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

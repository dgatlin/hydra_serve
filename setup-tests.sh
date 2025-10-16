#!/bin/bash

# HydraServe Test Environment Setup Script
echo "🔧 Setting up HydraServe test environment..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go not found. Installing Go..."
    if command -v brew &> /dev/null; then
        brew install go
    else
        echo "Please install Go manually: https://golang.org/dl/"
        exit 1
    fi
fi

# Check if Python virtual environment exists
if [ ! -d "venv" ]; then
    echo "🐍 Creating Python virtual environment..."
    python3 -m venv venv
fi

# Activate virtual environment and install Python dependencies
echo "📦 Installing Python dependencies..."
source venv/bin/activate
pip install -r requirements-test.txt

# Initialize Go modules for test directories
echo "🔨 Setting up Go test modules..."

# Gateway tests
cd tests/unit/gateway
go mod init gateway-test
go get github.com/golang-jwt/jwt/v5
go get github.com/gin-gonic/gin
go get github.com/prometheus/client_golang
go get go.uber.org/zap
go get go.opentelemetry.io/otel
cd ../../..

# Scheduler tests  
cd tests/unit/scheduler
go mod init scheduler-test
go get github.com/gin-gonic/gin
go get github.com/prometheus/client_golang
go get go.uber.org/zap
cd ../../..

# KV-Cache tests
cd tests/unit/kvcache
go mod init kvcache-test
go get github.com/gin-gonic/gin
go get github.com/prometheus/client_golang
go get go.uber.org/zap
cd ../../..

echo "✅ Test environment setup complete!"
echo ""
echo "To run tests:"
echo "  ./tests/run_all_tests.sh"

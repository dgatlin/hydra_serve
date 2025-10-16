#!/bin/bash

# Test Docker builds for all services

set -e

echo "🐳 Testing Docker Builds"
echo "======================="

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname $(dirname "$SCRIPT_DIR"))"

SERVICES=("gateway" "scheduler" "inference" "kvcache")
BUILD_SUCCESS=true

for service in "${SERVICES[@]}"; do
    echo ""
    echo "Building $service..."
    
    SERVICE_DIR="$ROOT_DIR/services/$service"
    
    if [ ! -f "$SERVICE_DIR/Dockerfile" ]; then
        echo "❌ Dockerfile not found for $service"
        BUILD_SUCCESS=false
        continue
    fi
    
    # Build image
    if docker build -t "hydraserve-$service:test" "$SERVICE_DIR"; then
        echo "✅ $service build succeeded"
        
        # Check image size
        SIZE=$(docker images "hydraserve-$service:test" --format "{{.Size}}")
        echo "   Image size: $SIZE"
        
        # Basic validation: image should have an entrypoint/cmd
        ENTRYPOINT=$(docker inspect "hydraserve-$service:test" --format='{{.Config.Entrypoint}}')
        CMD=$(docker inspect "hydraserve-$service:test" --format='{{.Config.Cmd}}')
        
        if [ -z "$ENTRYPOINT" ] && [ -z "$CMD" ]; then
            echo "⚠️  Warning: No entrypoint or cmd defined"
        fi
        
    else
        echo "❌ $service build failed"
        BUILD_SUCCESS=false
    fi
done

echo ""
echo "Cleaning up test images..."
for service in "${SERVICES[@]}"; do
    docker rmi "hydraserve-$service:test" 2>/dev/null || true
done

if [ "$BUILD_SUCCESS" = true ]; then
    echo "✅ All Docker builds succeeded"
    exit 0
else
    echo "❌ Some Docker builds failed"
    exit 1
fi


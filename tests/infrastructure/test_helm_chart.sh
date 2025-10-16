#!/bin/bash

# Test Helm chart validation and deployment

set -e

echo "⎈ Testing Helm Chart"
echo "===================="

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname $(dirname "$SCRIPT_DIR"))"
CHART_DIR="$ROOT_DIR/infra/helm/hydraserve"

# Check if helm is installed
if ! command -v helm &> /dev/null; then
    echo "❌ helm not found. Please install Helm."
    exit 1
fi

echo "1. Testing Helm lint..."
if helm lint "$CHART_DIR"; then
    echo "✅ Helm lint passed"
else
    echo "❌ Helm lint failed"
    exit 1
fi

echo ""
echo "2. Testing template rendering..."
if helm template hydraserve "$CHART_DIR" > /dev/null; then
    echo "✅ Helm template rendering succeeded"
else
    echo "❌ Helm template rendering failed"
    exit 1
fi

echo ""
echo "3. Checking generated manifests..."
MANIFESTS=$(helm template hydraserve "$CHART_DIR")

# Check for required Kubernetes resources
if echo "$MANIFESTS" | grep -q "kind: Deployment"; then
    echo "✅ Contains Deployment resources"
else
    echo "❌ Missing Deployment resources"
    exit 1
fi

if echo "$MANIFESTS" | grep -q "kind: Service"; then
    echo "✅ Contains Service resources"
else
    echo "⚠️  Warning: No Service resources found"
fi

echo ""
echo "4. Validating with different values..."

# Test with custom values
cat > /tmp/test-values.yaml <<EOF
gateway:
  replicaCount: 2
inference:
  gpu:
    enabled: false
EOF

if helm template hydraserve "$CHART_DIR" -f /tmp/test-values.yaml > /dev/null; then
    echo "✅ Custom values rendering succeeded"
else
    echo "❌ Custom values rendering failed"
    rm -f /tmp/test-values.yaml
    exit 1
fi

rm -f /tmp/test-values.yaml

echo ""
echo "5. Checking for required templates..."

REQUIRED_FILES=(
    "Chart.yaml"
    "values.yaml"
    "templates/_helpers.tpl"
)

for file in "${REQUIRED_FILES[@]}"; do
    if [ -f "$CHART_DIR/$file" ]; then
        echo "✅ Found $file"
    else
        echo "❌ Missing $file"
        exit 1
    fi
done

echo ""
echo "✅ All Helm chart tests passed"


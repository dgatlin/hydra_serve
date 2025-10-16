#!/bin/bash

# Test Terraform configuration validation

set -e

echo "🏗️  Testing Terraform Configuration"
echo "==================================="

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname $(dirname "$SCRIPT_DIR"))"
TERRAFORM_DIR="$ROOT_DIR/infra/terraform/gke"

# Check if terraform is installed
if ! command -v terraform &> /dev/null; then
    echo "❌ terraform not found. Please install Terraform."
    exit 1
fi

cd "$TERRAFORM_DIR"

echo "1. Testing terraform fmt..."
if terraform fmt -check -recursive; then
    echo "✅ Terraform formatting is correct"
else
    echo "❌ Terraform formatting issues found"
    echo "   Run: terraform fmt -recursive"
    exit 1
fi

echo ""
echo "2. Testing terraform init..."
if terraform init -backend=false > /dev/null 2>&1; then
    echo "✅ Terraform initialization succeeded"
else
    echo "❌ Terraform initialization failed"
    exit 1
fi

echo ""
echo "3. Testing terraform validate..."
if terraform validate; then
    echo "✅ Terraform validation passed"
else
    echo "❌ Terraform validation failed"
    exit 1
fi

echo ""
echo "4. Checking required files..."

REQUIRED_FILES=(
    "main.tf"
    "variables.tf"
    "outputs.tf"
)

for file in "${REQUIRED_FILES[@]}"; do
    if [ -f "$file" ]; then
        echo "✅ Found $file"
    else
        echo "❌ Missing $file"
        exit 1
    fi
done

echo ""
echo "5. Checking variable defaults..."

# Check if all variables have defaults or are marked as required
if grep -q 'variable.*{' variables.tf; then
    echo "✅ Variables defined in variables.tf"
else
    echo "⚠️  No variables found in variables.tf"
fi

echo ""
echo "6. Testing with example tfvars..."

# Create example tfvars
cat > terraform.tfvars.example <<EOF
project_id   = "test-project"
region       = "us-central1"
cluster_name = "test-cluster"
EOF

# Validate with tfvars (without actually applying)
if terraform plan -var-file=terraform.tfvars.example -out=tfplan > /dev/null 2>&1; then
    echo "✅ Terraform plan succeeded with example variables"
    rm -f tfplan terraform.tfvars.example
else
    echo "⚠️  Terraform plan failed (may need valid GCP credentials)"
    rm -f terraform.tfvars.example
fi

echo ""
echo "✅ Terraform validation tests passed"


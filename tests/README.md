# HydraServe Test Suite

Centralized testing for all HydraServe components.

## 📁 Directory Structure

```
tests/
├── unit/              # Unit tests for all services
│   ├── gateway/       # Gateway service tests (Go)
│   ├── scheduler/     # Scheduler service tests (Go)
│   ├── inference/     # Inference service tests (Python)
│   └── kvcache/       # KV-Cache service tests (Go)
│
├── integration/       # Integration tests
│   ├── docker-compose.test.yaml
│   ├── run_integration_tests.sh
│   └── test_end_to_end.py
│
└── infrastructure/    # Infrastructure validation tests
    ├── test_docker_builds.sh
    ├── test_helm_chart.sh
    └── test_terraform.sh
```

## 🧪 Running Tests

### All Tests
```bash
# From project root
make test               # Run all unit tests
make test-integration   # Run integration tests
make test-all          # Run everything
```

### Unit Tests

**All unit tests:**
```bash
./tests/run_all_tests.sh
```

**Per service:**
```bash
# Gateway (Go)
cd tests/unit/gateway && go test -v

# Scheduler (Go)
cd tests/unit/scheduler && go test -v

# KV-Cache (Go)
cd tests/unit/kvcache && go test -v

# Inference (Python)
cd tests/unit/inference && pytest -v
```

### Integration Tests
```bash
cd tests/integration
./run_integration_tests.sh
```

### Infrastructure Tests
```bash
# Test all Docker builds
./tests/infrastructure/test_docker_builds.sh

# Test Helm chart
./tests/infrastructure/test_helm_chart.sh

# Test Terraform
./tests/infrastructure/test_terraform.sh
```

## 📊 Test Coverage

### Unit Tests (17 files)
- **Gateway**: 7 test files
  - config_test.go
  - auth_test.go
  - logging_test.go
  - ratelimit_test.go
  - tracing_test.go
  - gateway_test.go
  - telemetry_test.go

- **Scheduler**: 4 test files
  - allocator_test.go
  - batcher_test.go
  - config_test.go
  - registry_test.go

- **Inference**: 4 test files
  - test_config.py
  - test_engine.py
  - test_models.py
  - test_router.py

- **KV-Cache**: 2 test files
  - cache_test.go
  - config_test.go

### Integration Tests
- End-to-end request flows
- Service-to-service communication
- Health checks and readiness
- Error handling
- Concurrent requests

### Infrastructure Tests
- Docker build validation
- Helm chart linting and templating
- Terraform validation

## 🔧 Requirements

### For Go Tests
```bash
go version 1.21+
```

### For Python Tests
```bash
python 3.10+
pip install pytest pytest-asyncio pytest-mock httpx
```

### For Integration Tests
```bash
docker-compose
pytest
requests
```

### For Infrastructure Tests
```bash
docker
helm
terraform
```

## ✅ Test Execution Guide

### Quick Test
```bash
# Fast unit tests only
./tests/run_all_tests.sh
```

### Full Test Suite
```bash
# 1. Unit tests
./tests/run_all_tests.sh

# 2. Integration tests (requires Docker)
cd tests/integration && ./run_integration_tests.sh

# 3. Infrastructure tests
./tests/infrastructure/test_docker_builds.sh
./tests/infrastructure/test_helm_chart.sh
./tests/infrastructure/test_terraform.sh
```

### CI/CD
Tests run automatically via GitHub Actions on:
- Pull requests
- Pushes to main/develop branches

See `.github/workflows/` for CI configuration.

## 📝 Writing New Tests

### Go Tests
```go
// tests/unit/<service>/<feature>_test.go
package <service>_test

import "testing"

func TestFeature(t *testing.T) {
    // Test implementation
}
```

### Python Tests
```python
# tests/unit/inference/test_<feature>.py
import pytest

def test_feature():
    # Test implementation
    assert True
```

## 🎯 Test Goals

- **Coverage**: >80% for all services
- **Speed**: Unit tests <30 seconds
- **Integration**: <5 minutes
- **All tests**: <15 minutes

## 🐛 Troubleshooting

### Go tests fail with import errors
```bash
cd tests/unit/<service>
go mod init tests/<service>
go mod tidy
```

### Python tests can't find modules
```bash
export PYTHONPATH="${PYTHONPATH}:$(pwd)/services/inference"
cd tests/unit/inference
pytest -v
```

### Integration tests timeout
```bash
# Increase service startup wait time
# Edit: tests/integration/test_end_to_end.py
# Change: max_retries = 30  # to higher value
```

## 📚 Additional Resources

- [Testing Best Practices](../docs/testing.md)
- [CI/CD Pipeline](../ci/README.md)
- [Contributing Guide](../CONTRIBUTING.md)


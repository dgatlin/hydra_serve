"""Tests for FastAPI router endpoints"""

import pytest
from fastapi.testclient import TestClient
from unittest.mock import Mock, AsyncMock, patch
from app.models import GenerateRequest, GenerateResponse, TokenChunk, GenerationStats


@pytest.fixture
def mock_engine():
    """Create a mock inference engine"""
    engine = Mock()
    engine.is_ready = Mock(return_value=True)
    engine.get_loaded_models = Mock(return_value=["model-1", "model-2"])
    engine.get_loaded_adapters = Mock(return_value=["adapter-1"])
    engine.load_model = AsyncMock(return_value=True)
    engine.unload_model = AsyncMock(return_value=True)
    engine.load_adapter = AsyncMock(return_value=True)
    engine.get_metrics = Mock(return_value={
        "loaded_models": 2,
        "loaded_adapters": 1,
        "backend": "vllm",
        "ready": True
    })
    
    # Mock generation
    async def mock_generate(request):
        chunk = TokenChunk(
            text="Test response",
            token_id=100,
            is_finished=True,
            finish_reason="stop"
        )
        stats = GenerationStats(
            prompt_tokens=10,
            completion_tokens=5,
            total_tokens=15,
            tokens_per_second=100.0
        )
        yield GenerateResponse(
            request_id="test-req",
            chunk=chunk,
            stats=stats
        )
    
    engine.generate = mock_generate
    
    return engine


@pytest.fixture
def app(mock_engine):
    """Create FastAPI app with mocked engine"""
    from app.router import router
    from fastapi import FastAPI
    
    application = FastAPI()
    application.include_router(router, prefix="/v1")
    application.state.engine = mock_engine
    
    return application


@pytest.fixture
def client(app):
    """Create test client"""
    return TestClient(app)


def test_list_models(client):
    """Test listing loaded models"""
    response = client.get("/v1/models")
    
    assert response.status_code == 200
    models = response.json()
    assert isinstance(models, list)
    assert "model-1" in models
    assert "model-2" in models


def test_load_model(client):
    """Test loading a model"""
    request_data = {
        "model_name": "mistralai/Mistral-7B-v0.1",
        "quantization": "int4"
    }
    
    response = client.post("/v1/models/load", json=request_data)
    
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "success"
    assert data["model"] == "mistralai/Mistral-7B-v0.1"


def test_unload_model(client):
    """Test unloading a model"""
    response = client.post("/v1/models/unload?model_name=test-model")
    
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "success"


def test_load_adapter(client):
    """Test loading a LoRA adapter"""
    request_data = {
        "model_name": "mistral",
        "adapter_name": "my-adapter",
        "adapter_path": "/path/to/adapter"
    }
    
    response = client.post("/v1/adapters/load", json=request_data)
    
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "success"
    assert data["adapter"] == "my-adapter"


def test_list_adapters(client):
    """Test listing loaded adapters"""
    response = client.get("/v1/adapters")
    
    assert response.status_code == 200
    adapters = response.json()
    assert isinstance(adapters, list)
    assert "adapter-1" in adapters


def test_get_metrics(client):
    """Test getting engine metrics"""
    response = client.get("/v1/metrics")
    
    assert response.status_code == 200
    metrics = response.json()
    assert metrics["loaded_models"] == 2
    assert metrics["backend"] == "vllm"
    assert metrics["ready"] is True


def test_generate_not_ready(mock_engine):
    """Test generate when engine not ready"""
    mock_engine.is_ready = Mock(return_value=False)
    
    from app.router import router
    from fastapi import FastAPI
    
    app = FastAPI()
    app.include_router(router, prefix="/v1")
    app.state.engine = mock_engine
    
    client = TestClient(app)
    request_data = {
        "model": "test-model",
        "prompt": "Test",
        "stream": False
    }
    
    response = client.post("/v1/generate", json=request_data)
    assert response.status_code == 503


def test_load_model_failure(mock_engine):
    """Test model loading failure"""
    mock_engine.load_model = AsyncMock(return_value=False)
    
    from app.router import router
    from fastapi import FastAPI
    
    app = FastAPI()
    app.include_router(router, prefix="/v1")
    app.state.engine = mock_engine
    
    client = TestClient(app)
    request_data = {
        "model_name": "invalid-model"
    }
    
    response = client.post("/v1/models/load", json=request_data)
    assert response.status_code == 500


def test_invalid_request_body(client):
    """Test with invalid request body"""
    response = client.post("/v1/generate", json={"invalid": "data"})
    assert response.status_code == 422  # Validation error


"""Tests for inference engine"""

import pytest
import pytest_asyncio
from app.config import Settings
from app.engine import InferenceEngine
from app.models import GenerateRequest


@pytest.fixture
def settings():
    return Settings(
        backend="vllm",
        model_name=None,  # Don't load model in tests
        telemetry_enabled=False
    )


@pytest_asyncio.fixture
async def engine(settings):
    eng = InferenceEngine(settings)
    await eng.initialize()
    yield eng
    await eng.shutdown()


@pytest.mark.asyncio
async def test_engine_initialization(engine):
    assert engine.is_ready()
    assert engine.backend is not None


@pytest.mark.asyncio
async def test_generate_mock(engine):
    """Test generation in mock mode (without actual model)"""
    request = GenerateRequest(
        model="test-model",
        prompt="Hello, world!",
        max_tokens=50,
        temperature=0.7
    )
    
    responses = []
    async for response in engine.generate(request):
        responses.append(response)
    
    assert len(responses) > 0
    assert responses[-1].chunk is not None
    assert responses[-1].chunk.is_finished


@pytest.mark.asyncio
async def test_load_model(engine):
    """Test model loading"""
    success = await engine.load_model("test-model")
    assert success
    assert "test-model" in engine.get_loaded_models()


@pytest.mark.asyncio
async def test_unload_model(engine):
    """Test model unloading"""
    await engine.load_model("test-model")
    success = await engine.unload_model("test-model")
    assert success
    assert "test-model" not in engine.get_loaded_models()


@pytest.mark.asyncio
async def test_get_metrics(engine):
    """Test metrics retrieval"""
    metrics = engine.get_metrics()
    assert "loaded_models" in metrics
    assert "backend" in metrics
    assert metrics["backend"] == "vllm"


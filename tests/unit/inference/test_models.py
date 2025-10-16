"""Tests for Pydantic models"""

import pytest
from pydantic import ValidationError
from app.models import (
    GenerateRequest,
    TokenChunk,
    GenerationStats,
    GenerateResponse,
    ChatMessage,
    ChatRequest,
    ModelInfo,
    LoadModelRequest,
    LoadAdapterRequest
)


def test_generate_request_valid():
    """Test valid generate request"""
    req = GenerateRequest(
        model="test-model",
        prompt="Hello, world!",
        max_tokens=100,
        temperature=0.7,
        top_p=0.9
    )
    
    assert req.model == "test-model"
    assert req.prompt == "Hello, world!"
    assert req.max_tokens == 100
    assert req.temperature == 0.7
    assert req.stream is True  # Default


def test_generate_request_defaults():
    """Test generate request default values"""
    req = GenerateRequest(
        model="test-model",
        prompt="Test"
    )
    
    assert req.max_tokens == 100
    assert req.temperature == 0.7
    assert req.top_p == 1.0
    assert req.top_k == 50
    assert req.repetition_penalty == 1.0
    assert req.stream is True


def test_generate_request_temperature_validation():
    """Test temperature must be within valid range"""
    # Valid temperatures
    GenerateRequest(model="test", prompt="test", temperature=0.0)
    GenerateRequest(model="test", prompt="test", temperature=2.0)
    
    # Invalid temperatures
    with pytest.raises(ValidationError):
        GenerateRequest(model="test", prompt="test", temperature=-0.1)
    
    with pytest.raises(ValidationError):
        GenerateRequest(model="test", prompt="test", temperature=2.1)


def test_generate_request_top_p_validation():
    """Test top_p must be within valid range"""
    # Valid
    GenerateRequest(model="test", prompt="test", top_p=0.5)
    
    # Invalid
    with pytest.raises(ValidationError):
        GenerateRequest(model="test", prompt="test", top_p=-0.1)
    
    with pytest.raises(ValidationError):
        GenerateRequest(model="test", prompt="test", top_p=1.1)


def test_token_chunk():
    """Test TokenChunk model"""
    chunk = TokenChunk(
        text="Hello",
        token_id=123,
        logprob=-0.5,
        is_finished=False
    )
    
    assert chunk.text == "Hello"
    assert chunk.token_id == 123
    assert chunk.logprob == -0.5
    assert chunk.is_finished is False
    assert chunk.finish_reason is None


def test_generation_stats():
    """Test GenerationStats model"""
    stats = GenerationStats(
        prompt_tokens=10,
        completion_tokens=20,
        total_tokens=30,
        time_to_first_token_ms=50,
        total_time_ms=200,
        tokens_per_second=100.0,
        cache_hit=True
    )
    
    assert stats.prompt_tokens == 10
    assert stats.completion_tokens == 20
    assert stats.total_tokens == 30
    assert stats.cache_hit is True


def test_generate_response():
    """Test GenerateResponse model"""
    chunk = TokenChunk(text="test", token_id=1, is_finished=True)
    stats = GenerationStats(
        prompt_tokens=5,
        completion_tokens=10,
        total_tokens=15
    )
    
    response = GenerateResponse(
        request_id="req-123",
        chunk=chunk,
        stats=stats
    )
    
    assert response.request_id == "req-123"
    assert response.chunk.text == "test"
    assert response.stats.total_tokens == 15
    assert response.error is None


def test_chat_message():
    """Test ChatMessage model"""
    msg = ChatMessage(
        role="user",
        content="Hello!",
        name="Alice"
    )
    
    assert msg.role == "user"
    assert msg.content == "Hello!"
    assert msg.name == "Alice"


def test_chat_request():
    """Test ChatRequest model"""
    messages = [
        ChatMessage(role="system", content="You are helpful"),
        ChatMessage(role="user", content="Hello!")
    ]
    
    req = ChatRequest(
        model="test-model",
        messages=messages,
        max_tokens=100
    )
    
    assert req.model == "test-model"
    assert len(req.messages) == 2
    assert req.max_tokens == 100


def test_model_info():
    """Test ModelInfo model"""
    info = ModelInfo(
        model_id="model-1",
        model_name="Mistral-7B",
        backend="vllm",
        quantization="int4",
        max_context_length=4096,
        supports_lora=True
    )
    
    assert info.model_id == "model-1"
    assert info.backend == "vllm"
    assert info.supports_lora is True


def test_load_model_request():
    """Test LoadModelRequest model"""
    req = LoadModelRequest(
        model_name="mistralai/Mistral-7B-v0.1",
        quantization="int4",
        tensor_parallel_size=2
    )
    
    assert req.model_name == "mistralai/Mistral-7B-v0.1"
    assert req.quantization == "int4"
    assert req.tensor_parallel_size == 2


def test_load_adapter_request():
    """Test LoadAdapterRequest model"""
    req = LoadAdapterRequest(
        model_name="mistral",
        adapter_name="customer-support",
        adapter_path="/path/to/adapter",
        scale=0.8
    )
    
    assert req.model_name == "mistral"
    assert req.adapter_name == "customer-support"
    assert req.scale == 0.8


def test_adapter_scale_validation():
    """Test adapter scale must be between 0 and 1"""
    # Valid
    LoadAdapterRequest(
        model_name="test",
        adapter_name="test",
        adapter_path="path",
        scale=0.5
    )
    
    # Invalid
    with pytest.raises(ValidationError):
        LoadAdapterRequest(
            model_name="test",
            adapter_name="test",
            adapter_path="path",
            scale=-0.1
        )
    
    with pytest.raises(ValidationError):
        LoadAdapterRequest(
            model_name="test",
            adapter_name="test",
            adapter_path="path",
            scale=1.1
        )


def test_generate_request_with_adapter():
    """Test generate request with LoRA adapter"""
    req = GenerateRequest(
        model="base-model",
        prompt="Test",
        adapter="my-adapter"
    )
    
    assert req.adapter == "my-adapter"


def test_generate_request_with_session():
    """Test generate request with session ID for KV-cache"""
    req = GenerateRequest(
        model="model",
        prompt="Test",
        session_id="session-123"
    )
    
    assert req.session_id == "session-123"


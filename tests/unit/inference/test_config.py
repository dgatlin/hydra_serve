"""Tests for configuration module"""

import os
import pytest
from app.config import get_settings, Settings


def test_settings_defaults():
    """Test default settings values"""
    settings = Settings()
    
    assert settings.port == 8000
    assert settings.host == "0.0.0.0"
    assert settings.backend == "vllm"
    assert settings.enable_lora is True
    assert settings.tensor_parallel_size == 1
    assert settings.gpu_memory_utilization == 0.9


def test_settings_from_env(monkeypatch):
    """Test settings override from environment"""
    monkeypatch.setenv("PORT", "9000")
    monkeypatch.setenv("BACKEND", "tensorrt")
    monkeypatch.setenv("ENABLE_LORA", "false")
    monkeypatch.setenv("GPU_MEMORY_UTILIZATION", "0.7")
    
    settings = Settings()
    
    assert settings.port == 9000
    assert settings.backend == "tensorrt"
    assert settings.enable_lora is False
    assert settings.gpu_memory_utilization == 0.7


def test_model_configuration(monkeypatch):
    """Test model configuration settings"""
    monkeypatch.setenv("MODEL_NAME", "mistralai/Mistral-7B-v0.1")
    monkeypatch.setenv("QUANTIZATION", "int4")
    monkeypatch.setenv("MAX_MODEL_LEN", "4096")
    
    settings = Settings()
    
    assert settings.model_name == "mistralai/Mistral-7B-v0.1"
    assert settings.quantization == "int4"
    assert settings.max_model_len == 4096


def test_quantization_settings(monkeypatch):
    """Test quantization configuration"""
    monkeypatch.setenv("LOAD_IN_8BIT", "true")
    settings = Settings()
    assert settings.load_in_8bit is True
    
    monkeypatch.setenv("LOAD_IN_4BIT", "true")
    settings = Settings()
    assert settings.load_in_4bit is True


def test_service_addresses(monkeypatch):
    """Test service address configuration"""
    monkeypatch.setenv("SCHEDULER_ADDRESS", "custom-scheduler:50051")
    monkeypatch.setenv("KVCACHE_ADDRESS", "custom-cache:50052")
    monkeypatch.setenv("REDIS_URL", "redis://custom:6379")
    
    settings = Settings()
    
    assert settings.scheduler_address == "custom-scheduler:50051"
    assert settings.kvcache_address == "custom-cache:50052"
    assert settings.redis_url == "redis://custom:6379"


def test_telemetry_configuration(monkeypatch):
    """Test telemetry settings"""
    monkeypatch.setenv("TELEMETRY_ENABLED", "false")
    monkeypatch.setenv("OTLP_ENDPOINT", "custom-otel:4317")
    monkeypatch.setenv("SERVICE_NAME", "custom-inference")
    
    settings = Settings()
    
    assert settings.telemetry_enabled is False
    assert settings.otlp_endpoint == "custom-otel:4317"
    assert settings.service_name == "custom-inference"


def test_vllm_specific_settings(monkeypatch):
    """Test vLLM-specific configuration"""
    monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "4")
    monkeypatch.setenv("PIPELINE_PARALLEL_SIZE", "2")
    monkeypatch.setenv("MAX_NUM_SEQS", "512")
    monkeypatch.setenv("MAX_NUM_BATCHED_TOKENS", "8192")
    
    settings = Settings()
    
    assert settings.tensor_parallel_size == 4
    assert settings.pipeline_parallel_size == 2
    assert settings.max_num_seqs == 512
    assert settings.max_num_batched_tokens == 8192


def test_limits_configuration(monkeypatch):
    """Test limit settings"""
    monkeypatch.setenv("MAX_TOKENS", "4096")
    monkeypatch.setenv("MAX_BATCH_SIZE", "64")
    
    settings = Settings()
    
    assert settings.max_tokens == 4096
    assert settings.max_batch_size == 64


def test_get_settings_caching():
    """Test that get_settings returns cached instance"""
    settings1 = get_settings()
    settings2 = get_settings()
    
    assert settings1 is settings2


def test_debug_mode(monkeypatch):
    """Test debug mode configuration"""
    monkeypatch.setenv("DEBUG", "true")
    monkeypatch.setenv("LOG_LEVEL", "DEBUG")
    
    settings = Settings()
    
    assert settings.debug is True
    assert settings.log_level == "DEBUG"


def test_multi_gpu_defaults():
    """Test multi-GPU default configuration"""
    settings = Settings()
    
    assert settings.tensor_parallel_size == 1
    assert settings.pipeline_parallel_size == 1
    # Default: 1×1 = 1 GPU


def test_multi_gpu_tensor_parallelism(monkeypatch):
    """Test tensor parallelism configuration for 70B models"""
    monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "4")
    monkeypatch.setenv("PIPELINE_PARALLEL_SIZE", "1")
    monkeypatch.setenv("MODEL_NAME", "meta-llama/Llama-2-70b-hf")
    
    settings = Settings()
    
    assert settings.tensor_parallel_size == 4
    assert settings.pipeline_parallel_size == 1
    assert settings.model_name == "meta-llama/Llama-2-70b-hf"
    # 4×1 = 4 GPUs for tensor parallelism


def test_multi_gpu_hybrid_parallelism(monkeypatch):
    """Test hybrid tensor + pipeline parallelism"""
    monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "2")
    monkeypatch.setenv("PIPELINE_PARALLEL_SIZE", "2")
    
    settings = Settings()
    
    assert settings.tensor_parallel_size == 2
    assert settings.pipeline_parallel_size == 2
    # 2×2 = 4 GPUs total


def test_multi_gpu_large_model(monkeypatch):
    """Test configuration for 405B models"""
    monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "8")
    monkeypatch.setenv("PIPELINE_PARALLEL_SIZE", "1")
    monkeypatch.setenv("GPU_MEMORY_UTILIZATION", "0.95")
    monkeypatch.setenv("MODEL_NAME", "meta-llama/Llama-3-405b")
    
    settings = Settings()
    
    assert settings.tensor_parallel_size == 8
    assert settings.pipeline_parallel_size == 1
    assert settings.gpu_memory_utilization == 0.95
    assert settings.model_name == "meta-llama/Llama-3-405b"
    # 8×1 = 8 GPUs for 405B model


"""Configuration management"""

from functools import lru_cache
from typing import Optional

from pydantic import Field
from pydantic_settings import BaseSettings


class Settings(BaseSettings):
    """Application settings"""
    
    # Server
    port: int = Field(default=8000, env="PORT")
    host: str = Field(default="0.0.0.0", env="HOST")
    debug: bool = Field(default=False, env="DEBUG")
    log_level: str = Field(default="INFO", env="LOG_LEVEL")
    
    # Inference Backend
    backend: str = Field(default="vllm", env="BACKEND")  # vllm, tensorrt, tgi
    
    # Model
    model_name: Optional[str] = Field(default=None, env="MODEL_NAME")
    model_path: Optional[str] = Field(default=None, env="MODEL_PATH")
    
    # Quantization
    quantization: Optional[str] = Field(default=None, env="QUANTIZATION")  # fp16, int8, int4
    load_in_8bit: bool = Field(default=False, env="LOAD_IN_8BIT")
    load_in_4bit: bool = Field(default=False, env="LOAD_IN_4BIT")
    
    # PEFT
    enable_lora: bool = Field(default=True, env="ENABLE_LORA")
    lora_cache_size: int = Field(default=10, env="LORA_CACHE_SIZE")
    
    # vLLM specific - Multi-GPU Configuration
    tensor_parallel_size: int = Field(default=1, env="TENSOR_PARALLEL_SIZE")
    pipeline_parallel_size: int = Field(default=1, env="PIPELINE_PARALLEL_SIZE")
    max_model_len: Optional[int] = Field(default=None, env="MAX_MODEL_LEN")
    gpu_memory_utilization: float = Field(default=0.9, env="GPU_MEMORY_UTILIZATION")
    max_num_seqs: int = Field(default=256, env="MAX_NUM_SEQS")
    max_num_batched_tokens: Optional[int] = Field(default=None, env="MAX_NUM_BATCHED_TOKENS")
    
    # Scheduler
    scheduler_address: str = Field(default="scheduler:50051", env="SCHEDULER_ADDRESS")
    
    # KV-Cache
    kvcache_enabled: bool = Field(default=True, env="KVCACHE_ENABLED")
    kvcache_address: str = Field(default="kvcache:50052", env="KVCACHE_ADDRESS")
    redis_url: str = Field(default="redis://localhost:6379", env="REDIS_URL")
    
    # Telemetry
    telemetry_enabled: bool = Field(default=True, env="TELEMETRY_ENABLED")
    otlp_endpoint: str = Field(default="otel-collector:4317", env="OTLP_ENDPOINT")
    service_name: str = Field(default="hydraserve-inference", env="SERVICE_NAME")
    
    # Limits
    max_tokens: int = Field(default=2048, env="MAX_TOKENS")
    max_batch_size: int = Field(default=32, env="MAX_BATCH_SIZE")
    
    class Config:
        env_file = ".env"
        env_file_encoding = "utf-8"


@lru_cache()
def get_settings() -> Settings:
    """Get cached settings instance"""
    return Settings()


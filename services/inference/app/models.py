"""Data models for inference service"""

from typing import List, Optional
from pydantic import BaseModel, Field


class GenerateRequest(BaseModel):
    """Request for text generation"""
    model: str = Field(..., description="Model ID")
    prompt: str = Field(..., description="Input prompt")
    max_tokens: int = Field(default=100, description="Maximum tokens to generate")
    temperature: float = Field(default=0.7, ge=0.0, le=2.0)
    top_p: float = Field(default=1.0, ge=0.0, le=1.0)
    top_k: int = Field(default=50, ge=-1)
    repetition_penalty: float = Field(default=1.0, ge=0.0)
    stop: Optional[List[str]] = Field(default=None, description="Stop sequences")
    stream: bool = Field(default=True, description="Stream tokens")
    adapter: Optional[str] = Field(default=None, description="LoRA adapter name")
    session_id: Optional[str] = Field(default=None, description="Session ID for KV-cache")


class TokenChunk(BaseModel):
    """A chunk of generated text"""
    text: str
    token_id: int
    logprob: Optional[float] = None
    is_finished: bool = False
    finish_reason: Optional[str] = None


class GenerationStats(BaseModel):
    """Statistics for generation"""
    prompt_tokens: int = 0
    completion_tokens: int = 0
    total_tokens: int = 0
    time_to_first_token_ms: Optional[int] = None
    total_time_ms: Optional[int] = None
    tokens_per_second: Optional[float] = None
    cache_hit: bool = False


class GenerateResponse(BaseModel):
    """Response for text generation"""
    request_id: str
    chunk: Optional[TokenChunk] = None
    stats: Optional[GenerationStats] = None
    error: Optional[str] = None


class ChatMessage(BaseModel):
    """Chat message"""
    role: str = Field(..., description="Role: system, user, or assistant")
    content: str = Field(..., description="Message content")
    name: Optional[str] = Field(default=None, description="Optional name")


class ChatRequest(BaseModel):
    """Chat completion request"""
    model: str
    messages: List[ChatMessage]
    max_tokens: int = Field(default=100)
    temperature: float = Field(default=0.7, ge=0.0, le=2.0)
    top_p: float = Field(default=1.0, ge=0.0, le=1.0)
    stream: bool = Field(default=True)
    adapter: Optional[str] = None


class ModelInfo(BaseModel):
    """Information about a model"""
    model_id: str
    model_name: str
    backend: str
    quantization: Optional[str] = None
    max_context_length: int
    supports_lora: bool = False


class LoadModelRequest(BaseModel):
    """Request to load a model"""
    model_name: str
    model_path: Optional[str] = None
    quantization: Optional[str] = None
    tensor_parallel_size: int = 1


class LoadAdapterRequest(BaseModel):
    """Request to load a LoRA adapter"""
    model_name: str
    adapter_name: str
    adapter_path: str
    scale: float = Field(default=1.0, ge=0.0, le=1.0)


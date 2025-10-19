"""vLLM backend implementation"""

import asyncio
import logging
import time
from typing import AsyncIterator, Dict, Optional
import uuid

from app.backends.base import InferenceBackend
from app.config import Settings
from app.models import (
    GenerateRequest,
    GenerateResponse,
    TokenChunk,
    GenerationStats
)

logger = logging.getLogger(__name__)


class VLLMBackend(InferenceBackend):
    """vLLM-based inference backend"""
    
    def __init__(self, settings: Settings):
        self.settings = settings
        self.llm = None
        self.loaded_models: Dict[str, any] = {}
        self.sampling_params_cache = {}
        
    async def initialize(self):
        """Initialize vLLM engine"""
        try:
            # Import vLLM (lazy import)
            from vllm import LLM, SamplingParams
            from vllm.lora.request import LoRARequest
            
            self.LLM = LLM
            self.SamplingParams = SamplingParams
            self.LoRARequest = LoRARequest
            
            logger.info("vLLM backend initialized")
        except ImportError as e:
            logger.error(f"Failed to import vLLM: {e}")
            logger.warning("Running in mock mode (vLLM not available)")
            self.LLM = None
    
    async def shutdown(self):
        """Shutdown vLLM engine"""
        if self.llm:
            # vLLM doesn't have explicit shutdown
            self.llm = None
        self.loaded_models.clear()
    
    async def load_model(self, model_name: str):
        """Load a model with vLLM"""
        if self.LLM is None:
            logger.warning("vLLM not available, mock mode")
            self.loaded_models[model_name] = "mock"
            return
        
        try:
            logger.info(f"Loading model with vLLM: {model_name}")
            
            # Create vLLM engine with multi-GPU support
            llm = self.LLM(
                model=model_name,
                tensor_parallel_size=self.settings.tensor_parallel_size,
                pipeline_parallel_size=self.settings.pipeline_parallel_size,
                gpu_memory_utilization=self.settings.gpu_memory_utilization,
                max_model_len=self.settings.max_model_len,
                max_num_seqs=self.settings.max_num_seqs,
                max_num_batched_tokens=self.settings.max_num_batched_tokens,
                enable_lora=self.settings.enable_lora,
                quantization=self.settings.quantization,
            )
            
            self.loaded_models[model_name] = llm
            self.llm = llm  # Set as default
            
            logger.info(f"Model loaded successfully: {model_name}")
        except Exception as e:
            logger.error(f"Failed to load model {model_name}: {e}")
            raise
    
    async def unload_model(self, model_name: str):
        """Unload a model"""
        if model_name in self.loaded_models:
            del self.loaded_models[model_name]
            if self.llm and model_name == getattr(self.llm, 'model_name', None):
                self.llm = None
    
    async def load_adapter(self, model_name: str, adapter_name: str, adapter_path: str):
        """Load a LoRA adapter"""
        # vLLM loads adapters on-demand per request
        logger.info(f"Adapter {adapter_name} will be loaded on-demand for {model_name}")
    
    async def generate(self, request: GenerateRequest) -> AsyncIterator[GenerateResponse]:
        """Generate text using vLLM"""
        request_id = str(uuid.uuid4())
        start_time = time.time()
        first_token_time = None
        
        # Mock mode if vLLM not available
        if self.LLM is None:
            yield await self._generate_mock(request, request_id)
            return
        
        # Get or load model
        llm = self.loaded_models.get(request.model, self.llm)
        if llm is None:
            await self.load_model(request.model)
            llm = self.loaded_models[request.model]
        
        # Create sampling params
        sampling_params = self.SamplingParams(
            max_tokens=min(request.max_tokens, self.settings.max_tokens),
            temperature=request.temperature,
            top_p=request.top_p,
            top_k=request.top_k,
            repetition_penalty=request.repetition_penalty,
            stop=request.stop or [],
        )
        
        try:
            # Generate with vLLM
            # For streaming, we'd use llm.generate with stream=True
            # For now, we'll do non-streaming generation
            outputs = llm.generate([request.prompt], sampling_params)
            
            if first_token_time is None:
                first_token_time = time.time()
            
            for output in outputs:
                generated_text = output.outputs[0].text
                token_ids = output.outputs[0].token_ids
                
                # Create response
                chunk = TokenChunk(
                    text=generated_text,
                    token_id=token_ids[0] if token_ids else 0,
                    is_finished=True,
                    finish_reason="stop"
                )
                
                total_time_ms = int((time.time() - start_time) * 1000)
                ttft_ms = int((first_token_time - start_time) * 1000) if first_token_time else None
                
                stats = GenerationStats(
                    prompt_tokens=len(output.prompt_token_ids),
                    completion_tokens=len(token_ids),
                    total_tokens=len(output.prompt_token_ids) + len(token_ids),
                    time_to_first_token_ms=ttft_ms,
                    total_time_ms=total_time_ms,
                    tokens_per_second=(len(token_ids) / (total_time_ms / 1000.0)) if total_time_ms > 0 else 0.0,
                    cache_hit=False
                )
                
                yield GenerateResponse(
                    request_id=request_id,
                    chunk=chunk,
                    stats=stats
                )
        
        except Exception as e:
            logger.error(f"Generation error: {e}")
            yield GenerateResponse(
                request_id=request_id,
                error=str(e)
            )
    
    async def _generate_mock(self, request: GenerateRequest, request_id: str) -> GenerateResponse:
        """Mock generation for testing without vLLM"""
        await asyncio.sleep(0.1)  # Simulate processing
        
        mock_text = f"[Mock response for: {request.prompt[:50]}...]"
        
        chunk = TokenChunk(
            text=mock_text,
            token_id=100,
            is_finished=True,
            finish_reason="stop"
        )
        
        stats = GenerationStats(
            prompt_tokens=10,
            completion_tokens=20,
            total_tokens=30,
            time_to_first_token_ms=50,
            total_time_ms=100,
            tokens_per_second=200.0,
            cache_hit=False
        )
        
        return GenerateResponse(
            request_id=request_id,
            chunk=chunk,
            stats=stats
        )


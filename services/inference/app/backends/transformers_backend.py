"""Transformers backend implementation for CPU/local testing"""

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


class TransformersBackend(InferenceBackend):
    """HuggingFace Transformers backend (CPU-compatible)"""
    
    def __init__(self, settings: Settings):
        self.settings = settings
        self.model = None
        self.tokenizer = None
        self.loaded_models: Dict[str, any] = {}
        
    async def initialize(self):
        """Initialize Transformers backend"""
        try:
            logger.info("Transformers backend initialized")
        except Exception as e:
            logger.error(f"Failed to initialize: {e}")
            raise
    
    async def shutdown(self):
        """Shutdown backend"""
        if self.model:
            del self.model
            self.model = None
        if self.tokenizer:
            del self.tokenizer
            self.tokenizer = None
        self.loaded_models.clear()
    
    async def load_model(self, model_name: str):
        """Load a model with Transformers"""
        try:
            from transformers import AutoModelForCausalLM, AutoTokenizer
            import torch
            
            logger.info(f"Loading model: {model_name}")
            
            # Load tokenizer
            self.tokenizer = AutoTokenizer.from_pretrained(
                model_name,
                trust_remote_code=True
            )
            
            # Load model
            self.model = AutoModelForCausalLM.from_pretrained(
                model_name,
                torch_dtype=torch.float32,
                device_map="cpu",
                trust_remote_code=True,
                low_cpu_mem_usage=True
            )
            
            self.loaded_models[model_name] = {
                "model": self.model,
                "tokenizer": self.tokenizer
            }
            
            logger.info(f"Model loaded successfully: {model_name}")
        except Exception as e:
            logger.error(f"Failed to load model {model_name}: {e}")
            raise
    
    async def unload_model(self, model_name: str):
        """Unload a model"""
        if model_name in self.loaded_models:
            del self.loaded_models[model_name]
    
    async def load_adapter(self, model_name: str, adapter_name: str, adapter_path: str):
        """Load a LoRA adapter"""
        logger.info(f"Adapter loading not yet implemented for transformers backend")
    
    async def generate(self, request: GenerateRequest) -> AsyncIterator[GenerateResponse]:
        """Generate text using Transformers"""
        request_id = str(uuid.uuid4())
        start_time = time.time()
        
        try:
            import torch
            
            # Load model if not loaded
            if request.model not in self.loaded_models:
                await self.load_model(request.model)
            
            model_data = self.loaded_models[request.model]
            model = model_data["model"]
            tokenizer = model_data["tokenizer"]
            
            # Set padding token if not set
            if tokenizer.pad_token is None:
                tokenizer.pad_token = tokenizer.eos_token
            
            # Tokenize input with attention mask
            inputs = tokenizer(
                request.prompt, 
                return_tensors="pt",
                padding=True,
                truncation=True
            )
            
            first_token_time = time.time()
            
            # Generate
            logger.info(f"Generating {request.max_tokens} tokens...")
            with torch.no_grad():
                outputs = model.generate(
                    inputs.input_ids,
                    max_new_tokens=request.max_tokens,
                    temperature=request.temperature if request.temperature > 0 else 1.0,
                    top_p=request.top_p,
                    top_k=request.top_k,
                    do_sample=True if request.temperature > 0 else False,
                    pad_token_id=tokenizer.pad_token_id,
                    eos_token_id=tokenizer.eos_token_id,
                    num_return_sequences=1,
                )
            logger.info("Generation complete")
            
            # Decode output
            generated_text = tokenizer.decode(
                outputs[0][inputs.input_ids.shape[1]:],
                skip_special_tokens=True
            )
            
            # Create response
            chunk = TokenChunk(
                text=generated_text,
                token_id=0,
                is_finished=True,
                finish_reason="stop"
            )
            
            total_time_ms = int((time.time() - start_time) * 1000)
            ttft_ms = int((first_token_time - start_time) * 1000)
            
            stats = GenerationStats(
                prompt_tokens=inputs.input_ids.shape[1],
                completion_tokens=outputs.shape[1] - inputs.input_ids.shape[1],
                total_tokens=outputs.shape[1],
                time_to_first_token_ms=ttft_ms,
                total_time_ms=total_time_ms,
                tokens_per_second=(outputs.shape[1] - inputs.input_ids.shape[1]) / (total_time_ms / 1000.0) if total_time_ms > 0 else 0.0,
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


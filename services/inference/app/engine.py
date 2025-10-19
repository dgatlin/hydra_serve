"""Inference engine implementation"""

import asyncio
import logging
from typing import AsyncIterator, Dict, List, Optional

from app.config import Settings
from app.backends.vllm_backend import VLLMBackend
from app.backends.transformers_backend import TransformersBackend
from app.backends.base import InferenceBackend
from app.models import GenerateRequest, GenerateResponse, TokenChunk

logger = logging.getLogger(__name__)


class InferenceEngine:
    """Main inference engine orchestrating model serving"""
    
    def __init__(self, settings: Settings):
        self.settings = settings
        self.backend: Optional[InferenceBackend] = None
        self.loaded_models: Dict[str, bool] = {}
        self.loaded_adapters: Dict[str, str] = {}
        self._ready = False
        
    async def initialize(self):
        """Initialize the inference engine"""
        logger.info(f"Initializing inference engine with backend: {self.settings.backend}")
        
        # Create backend
        if self.settings.backend == "vllm":
            self.backend = VLLMBackend(self.settings)
        elif self.settings.backend == "transformers":
            self.backend = TransformersBackend(self.settings)
        else:
            raise ValueError(f"Unsupported backend: {self.settings.backend}")
        
        # Initialize backend
        await self.backend.initialize()
        
        # Load default model if specified
        if self.settings.model_name:
            await self.load_model(self.settings.model_name)
        
        self._ready = True
        logger.info("Inference engine initialized successfully")
    
    async def shutdown(self):
        """Shutdown the engine"""
        if self.backend:
            await self.backend.shutdown()
        self._ready = False
    
    def is_ready(self) -> bool:
        """Check if engine is ready"""
        return self._ready and self.backend is not None
    
    async def load_model(self, model_name: str) -> bool:
        """Load a model"""
        try:
            logger.info(f"Loading model: {model_name}")
            await self.backend.load_model(model_name)
            self.loaded_models[model_name] = True
            logger.info(f"Model loaded: {model_name}")
            return True
        except Exception as e:
            logger.error(f"Failed to load model {model_name}: {e}")
            return False
    
    async def unload_model(self, model_name: str) -> bool:
        """Unload a model"""
        try:
            await self.backend.unload_model(model_name)
            self.loaded_models.pop(model_name, None)
            return True
        except Exception as e:
            logger.error(f"Failed to unload model {model_name}: {e}")
            return False
    
    async def load_adapter(self, model_name: str, adapter_name: str, adapter_path: str) -> bool:
        """Load a LoRA adapter"""
        try:
            logger.info(f"Loading adapter {adapter_name} for model {model_name}")
            await self.backend.load_adapter(model_name, adapter_name, adapter_path)
            self.loaded_adapters[adapter_name] = adapter_path
            logger.info(f"Adapter loaded: {adapter_name}")
            return True
        except Exception as e:
            logger.error(f"Failed to load adapter {adapter_name}: {e}")
            return False
    
    async def generate(self, request: GenerateRequest) -> AsyncIterator[GenerateResponse]:
        """Generate text from prompt"""
        if not self.is_ready():
            raise RuntimeError("Engine not ready")
        
        # Ensure model is loaded
        if request.model not in self.loaded_models:
            await self.load_model(request.model)
        
        # Generate tokens
        async for response in self.backend.generate(request):
            yield response
    
    async def generate_batch(self, requests: List[GenerateRequest]) -> List[GenerateResponse]:
        """Generate for multiple requests (batched)"""
        if not self.is_ready():
            raise RuntimeError("Engine not ready")
        
        # For now, process sequentially
        # TODO: Implement true batching
        results = []
        for request in requests:
            result = []
            async for response in self.generate(request):
                result.append(response)
            results.append(result[-1] if result else None)
        
        return results
    
    def get_loaded_models(self) -> List[str]:
        """Get list of loaded models"""
        return list(self.loaded_models.keys())
    
    def get_loaded_adapters(self) -> List[str]:
        """Get list of loaded adapters"""
        return list(self.loaded_adapters.keys())
    
    def get_metrics(self) -> Dict:
        """Get engine metrics"""
        return {
            "loaded_models": len(self.loaded_models),
            "loaded_adapters": len(self.loaded_adapters),
            "backend": self.settings.backend,
            "ready": self._ready
        }


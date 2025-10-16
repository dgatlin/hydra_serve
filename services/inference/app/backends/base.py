"""Base interface for inference backends"""

from abc import ABC, abstractmethod
from typing import AsyncIterator

from app.models import GenerateRequest, GenerateResponse


class InferenceBackend(ABC):
    """Abstract base class for inference backends"""
    
    @abstractmethod
    async def initialize(self):
        """Initialize the backend"""
        pass
    
    @abstractmethod
    async def shutdown(self):
        """Shutdown the backend"""
        pass
    
    @abstractmethod
    async def load_model(self, model_name: str):
        """Load a model"""
        pass
    
    @abstractmethod
    async def unload_model(self, model_name: str):
        """Unload a model"""
        pass
    
    @abstractmethod
    async def load_adapter(self, model_name: str, adapter_name: str, adapter_path: str):
        """Load a LoRA adapter"""
        pass
    
    @abstractmethod
    async def generate(self, request: GenerateRequest) -> AsyncIterator[GenerateResponse]:
        """Generate text"""
        pass


"""Tests for multi-GPU inference functionality"""

import pytest
from unittest.mock import Mock, patch, MagicMock
from app.backends.vllm_backend import VLLMBackend
from app.config import Settings
from app.models import GenerateRequest


class TestMultiGPUConfiguration:
    """Test multi-GPU configuration handling"""
    
    def test_single_gpu_default(self):
        """Test default single GPU configuration"""
        settings = Settings()
        backend = VLLMBackend(settings)
        
        assert settings.tensor_parallel_size == 1
        assert settings.pipeline_parallel_size == 1
    
    def test_tensor_parallelism_4_gpu(self, monkeypatch):
        """Test 4-GPU tensor parallelism configuration"""
        monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "4")
        monkeypatch.setenv("PIPELINE_PARALLEL_SIZE", "1")
        
        settings = Settings()
        backend = VLLMBackend(settings)
        
        assert settings.tensor_parallel_size == 4
        assert settings.pipeline_parallel_size == 1
    
    def test_tensor_parallelism_8_gpu(self, monkeypatch):
        """Test 8-GPU tensor parallelism for 405B models"""
        monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "8")
        monkeypatch.setenv("PIPELINE_PARALLEL_SIZE", "1")
        monkeypatch.setenv("GPU_MEMORY_UTILIZATION", "0.95")
        
        settings = Settings()
        backend = VLLMBackend(settings)
        
        assert settings.tensor_parallel_size == 8
        assert settings.pipeline_parallel_size == 1
        assert settings.gpu_memory_utilization == 0.95
    
    def test_hybrid_parallelism(self, monkeypatch):
        """Test hybrid tensor + pipeline parallelism"""
        monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "2")
        monkeypatch.setenv("PIPELINE_PARALLEL_SIZE", "2")
        
        settings = Settings()
        backend = VLLMBackend(settings)
        
        assert settings.tensor_parallel_size == 2
        assert settings.pipeline_parallel_size == 2
        # Total GPUs: 2×2 = 4


class TestVLLMBackendMultiGPU:
    """Test vLLM backend with multi-GPU support"""
    
    @pytest.mark.asyncio
    async def test_load_model_with_tensor_parallel(self, monkeypatch):
        """Test model loading with tensor parallelism"""
        monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "4")
        settings = Settings()
        backend = VLLMBackend(settings)
        
        # Mock vLLM BEFORE initialize
        mock_llm_class = Mock(return_value=MagicMock())
        
        with patch('app.backends.vllm_backend.VLLMBackend') as mock_backend:
            # Set the mock on the backend instance
            backend.LLM = mock_llm_class
            backend.SamplingParams = Mock()
            backend.LoRARequest = Mock()
            
            await backend.load_model("meta-llama/Llama-2-70b-hf")
            
            # Verify LLM was called with correct tensor_parallel_size
            mock_llm_class.assert_called_once()
            call_kwargs = mock_llm_class.call_args[1]
            assert call_kwargs['tensor_parallel_size'] == 4
            assert call_kwargs['pipeline_parallel_size'] == 1
    
    @pytest.mark.asyncio
    async def test_load_model_with_pipeline_parallel(self, monkeypatch):
        """Test model loading with pipeline parallelism"""
        monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "2")
        monkeypatch.setenv("PIPELINE_PARALLEL_SIZE", "2")
        settings = Settings()
        backend = VLLMBackend(settings)
        
        # Mock vLLM BEFORE initialize
        mock_llm_class = Mock(return_value=MagicMock())
        
        with patch('app.backends.vllm_backend.VLLMBackend'):
            # Set the mock on the backend instance
            backend.LLM = mock_llm_class
            backend.SamplingParams = Mock()
            backend.LoRARequest = Mock()
            
            await backend.load_model("meta-llama/Llama-2-70b-hf")
            
            # Verify both parallelism settings
            call_kwargs = mock_llm_class.call_args[1]
            assert call_kwargs['tensor_parallel_size'] == 2
            assert call_kwargs['pipeline_parallel_size'] == 2


class TestMultiGPUModelSupport:
    """Test model size and GPU requirements"""
    
    def test_mistral_7b_single_gpu(self):
        """Test Mistral-7B fits on single GPU"""
        settings = Settings()
        settings.model_name = "mistralai/Mistral-7B-v0.1"
        
        # Should use default 1 GPU
        assert settings.tensor_parallel_size == 1
    
    def test_llama_70b_requires_4_gpu(self, monkeypatch):
        """Test LLaMA-70B configuration with 4 GPUs"""
        monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "4")
        monkeypatch.setenv("MODEL_NAME", "meta-llama/Llama-2-70b-hf")
        
        settings = Settings()
        
        assert settings.tensor_parallel_size == 4
        assert settings.model_name == "meta-llama/Llama-2-70b-hf"
    
    def test_llama_405b_requires_8_gpu(self, monkeypatch):
        """Test LLaMA-405B configuration with 8 GPUs"""
        monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "8")
        monkeypatch.setenv("MODEL_NAME", "meta-llama/Llama-3-405b")
        monkeypatch.setenv("GPU_MEMORY_UTILIZATION", "0.95")
        
        settings = Settings()
        
        assert settings.tensor_parallel_size == 8
        assert settings.model_name == "meta-llama/Llama-3-405b"
        assert settings.gpu_memory_utilization == 0.95


class TestMultiGPUMemoryUtilization:
    """Test GPU memory utilization settings for multi-GPU"""
    
    def test_default_memory_utilization(self):
        """Test default memory utilization"""
        settings = Settings()
        assert settings.gpu_memory_utilization == 0.9
    
    def test_aggressive_memory_for_large_models(self, monkeypatch):
        """Test higher memory utilization for large models"""
        monkeypatch.setenv("GPU_MEMORY_UTILIZATION", "0.95")
        settings = Settings()
        assert settings.gpu_memory_utilization == 0.95
    
    def test_conservative_memory_for_shared_gpu(self, monkeypatch):
        """Test lower memory utilization for shared environments"""
        monkeypatch.setenv("GPU_MEMORY_UTILIZATION", "0.7")
        settings = Settings()
        assert settings.gpu_memory_utilization == 0.7


class TestGPUCount:
    """Test total GPU count calculations"""
    
    def test_single_gpu_count(self):
        """Test single GPU configuration"""
        settings = Settings()
        total_gpus = settings.tensor_parallel_size * settings.pipeline_parallel_size
        assert total_gpus == 1
    
    def test_4_gpu_tensor_parallel_count(self, monkeypatch):
        """Test 4 GPU tensor parallel configuration"""
        monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "4")
        settings = Settings()
        total_gpus = settings.tensor_parallel_size * settings.pipeline_parallel_size
        assert total_gpus == 4
    
    def test_4_gpu_hybrid_count(self, monkeypatch):
        """Test 4 GPU hybrid configuration (2×2)"""
        monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "2")
        monkeypatch.setenv("PIPELINE_PARALLEL_SIZE", "2")
        settings = Settings()
        total_gpus = settings.tensor_parallel_size * settings.pipeline_parallel_size
        assert total_gpus == 4
    
    def test_8_gpu_count(self, monkeypatch):
        """Test 8 GPU configuration"""
        monkeypatch.setenv("TENSOR_PARALLEL_SIZE", "8")
        settings = Settings()
        total_gpus = settings.tensor_parallel_size * settings.pipeline_parallel_size
        assert total_gpus == 8


if __name__ == "__main__":
    pytest.main([__file__, "-v"])


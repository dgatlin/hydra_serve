"""GPU monitoring using NVIDIA Management Library"""

import logging
from typing import Optional, Dict, Any

logger = logging.getLogger(__name__)

try:
    import pynvml
    PYNVML_AVAILABLE = True
except ImportError:
    PYNVML_AVAILABLE = False
    logger.warning("pynvml not available, GPU monitoring disabled")


class GPUMonitor:
    """Monitor GPU metrics"""
    
    def __init__(self):
        self.initialized = False
        self.gpu_count = 0
        
        if PYNVML_AVAILABLE:
            try:
                pynvml.nvmlInit()
                self.gpu_count = pynvml.nvmlDeviceGetCount()
                self.initialized = True
                logger.info(f"GPU monitoring initialized with {self.gpu_count} GPU(s)")
            except Exception as e:
                logger.error(f"Failed to initialize GPU monitoring: {e}")
                self.initialized = False
    
    def get_gpu_metrics(self, gpu_id: int) -> Optional[Dict[str, Any]]:
        """Get metrics for a specific GPU"""
        if not self.initialized or gpu_id >= self.gpu_count:
            return None
        
        try:
            handle = pynvml.nvmlDeviceGetHandleByIndex(gpu_id)
            
            # Memory info
            mem_info = pynvml.nvmlDeviceGetMemoryInfo(handle)
            
            # Utilization
            util = pynvml.nvmlDeviceGetUtilizationRates(handle)
            
            # Temperature
            temp = pynvml.nvmlDeviceGetTemperature(handle, pynvml.NVML_TEMPERATURE_GPU)
            
            # Power usage (in milliwatts)
            power = pynvml.nvmlDeviceGetPowerUsage(handle) / 1000  # Convert to watts
            
            # Compute processes
            processes = pynvml.nvmlDeviceGetComputeRunningProcesses(handle)
            
            return {
                'gpu_id': gpu_id,
                'memory_used': mem_info.used,
                'memory_total': mem_info.total,
                'memory_used_percent': (mem_info.used / mem_info.total) * 100,
                'utilization_gpu': util.gpu,
                'utilization_memory': util.memory,
                'temperature': temp,
                'power_watts': power,
                'processes': len(processes),
                'memory_free': mem_info.free
            }
        except Exception as e:
            logger.debug(f"Failed to get GPU {gpu_id} metrics: {e}")
            return None
    
    def get_all_gpu_metrics(self) -> Dict[int, Dict[str, Any]]:
        """Get metrics for all GPUs"""
        metrics = {}
        for gpu_id in range(self.gpu_count):
            gpu_metrics = self.get_gpu_metrics(gpu_id)
            if gpu_metrics:
                metrics[gpu_id] = gpu_metrics
        return metrics
    
    def get_gpu_count(self) -> int:
        """Get number of GPUs"""
        return self.gpu_count
    
    def shutdown(self):
        """Shutdown GPU monitoring"""
        if PYNVML_AVAILABLE and self.initialized:
            try:
                pynvml.nvmlShutdown()
                self.initialized = False
            except Exception:
                pass


# Global GPU monitor instance
gpu_monitor = GPUMonitor()


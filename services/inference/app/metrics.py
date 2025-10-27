"""Prometheus metrics for inference service"""

import logging
from typing import Optional

from prometheus_client import CollectorRegistry, Counter, Histogram, Gauge, generate_latest, CONTENT_TYPE_LATEST

logger = logging.getLogger(__name__)

# Global registry
REGISTRY = CollectorRegistry()

# Request metrics
REQUEST_DURATION = Histogram(
    'inference_request_duration_seconds',
    'Request duration in seconds',
    ['model', 'backend', 'status'],
    registry=REGISTRY
)

REQUEST_COUNT = Counter(
    'inference_requests_total',
    'Total number of inference requests',
    ['model', 'backend', 'status'],
    registry=REGISTRY
)

# GPU metrics
GPU_MEMORY_USED = Gauge(
    'gpu_memory_used_bytes',
    'GPU memory used in bytes',
    ['gpu_id', 'node'],
    registry=REGISTRY
)

GPU_MEMORY_TOTAL = Gauge(
    'gpu_memory_total_bytes',
    'Total GPU memory in bytes',
    ['gpu_id', 'node'],
    registry=REGISTRY
)

GPU_UTILIZATION = Gauge(
    'gpu_utilization_percent',
    'GPU utilization percentage',
    ['gpu_id', 'node'],
    registry=REGISTRY
)

GPU_TEMPERATURE = Gauge(
    'gpu_temperature_celsius',
    'GPU temperature in Celsius',
    ['gpu_id', 'node'],
    registry=REGISTRY
)

# Latency breakdown metrics
LATENCY_BREAKDOWN = Histogram(
    'inference_latency_breakdown_seconds',
    'Latency breakdown by stage',
    ['model', 'stage'],  # stage: queue, cache_lookup, prompt, generation, streaming
    registry=REGISTRY
)

# Cache metrics
CACHE_LOOKUP_DURATION = Histogram(
    'cache_lookup_duration_seconds',
    'KV-cache lookup duration',
    ['model', 'hit'],
    registry=REGISTRY
)

CACHE_HITS = Counter(
    'cache_hits_total',
    'Total cache hits',
    ['model'],
    registry=REGISTRY
)

CACHE_MISSES = Counter(
    'cache_misses_total',
    'Total cache misses',
    ['model'],
    registry=REGISTRY
)

# Token metrics
TOKENS_GENERATED = Counter(
    'tokens_generated_total',
    'Total tokens generated',
    ['model'],
    registry=REGISTRY
)

TOKENS_PER_SECOND = Histogram(
    'tokens_per_second',
    'Tokens generated per second',
    ['model'],
    registry=REGISTRY
)

# Queue metrics
QUEUE_DEPTH = Gauge(
    'inference_queue_depth',
    'Current queue depth',
    ['model'],
    registry=REGISTRY
)

QUEUE_WAIT_TIME = Histogram(
    'inference_queue_wait_seconds',
    'Time spent waiting in queue',
    ['model'],
    registry=REGISTRY
)

# Time to First Token (TTFT)
TTFT = Histogram(
    'time_to_first_token_seconds',
    'Time to first token',
    ['model'],
    registry=REGISTRY
)

# Time Between Tokens (TBT)
TIME_BETWEEN_TOKENS = Histogram(
    'time_between_tokens_seconds',
    'Time between tokens',
    ['model'],
    registry=REGISTRY
)

# Batch metrics
BATCH_SIZE = Histogram(
    'batch_size_requests',
    'Number of requests in a batch',
    ['model'],
    registry=REGISTRY
)

BATCH_DURATION = Histogram(
    'batch_duration_seconds',
    'Duration of batch processing',
    ['model'],
    registry=REGISTRY
)


class MetricsCollector:
    """Collector for inference metrics"""
    
    def __init__(self):
        self.node_name: Optional[str] = None
        self.gpu_count: int = 0
    
    def set_node_name(self, node_name: str):
        """Set the node name for labels"""
        self.node_name = node_name
    
    def set_gpu_count(self, count: int):
        """Set the number of GPUs"""
        self.gpu_count = count
    
    def update_gpu_metrics(self, gpu_id: int, memory_used: int, memory_total: int, 
                          utilization: float, temperature: float):
        """Update GPU metrics"""
        labels = {
            'gpu_id': str(gpu_id),
            'node': self.node_name or 'unknown'
        }
        
        GPU_MEMORY_USED.labels(**labels).set(memory_used)
        GPU_MEMORY_TOTAL.labels(**labels).set(memory_total)
        GPU_UTILIZATION.labels(**labels).set(utilization)
        GPU_TEMPERATURE.labels(**labels).set(temperature)
    
    def record_request(self, model: str, backend: str, status: str, duration: float):
        """Record an inference request"""
        REQUEST_DURATION.labels(model=model, backend=backend, status=status).observe(duration)
        REQUEST_COUNT.labels(model=model, backend=backend, status=status).inc()
    
    def record_latency_breakdown(self, model: str, stage: str, duration: float):
        """Record latency breakdown by stage"""
        LATENCY_BREAKDOWN.labels(model=model, stage=stage).observe(duration)
    
    def record_cache_lookup(self, model: str, hit: bool, duration: float):
        """Record cache lookup"""
        CACHE_LOOKUP_DURATION.labels(model=model, hit=str(hit)).observe(duration)
        if hit:
            CACHE_HITS.labels(model=model).inc()
        else:
            CACHE_MISSES.labels(model=model).inc()
    
    def record_tokens(self, model: str, count: int, tokens_per_sec: float):
        """Record token generation metrics"""
        TOKENS_GENERATED.labels(model=model).inc(count)
        TOKENS_PER_SECOND.labels(model=model).observe(tokens_per_sec)
    
    def record_ttft(self, model: str, duration: float):
        """Record time to first token"""
        TTFT.labels(model=model).observe(duration)
    
    def record_time_between_tokens(self, model: str, duration: float):
        """Record time between tokens"""
        TIME_BETWEEN_TOKENS.labels(model=model).observe(duration)
    
    def update_queue_depth(self, model: str, depth: int):
        """Update queue depth"""
        QUEUE_DEPTH.labels(model=model).set(depth)
    
    def record_queue_wait(self, model: str, duration: float):
        """Record queue wait time"""
        QUEUE_WAIT_TIME.labels(model=model).observe(duration)
    
    def record_batch(self, model: str, size: int, duration: float):
        """Record batch processing metrics"""
        BATCH_SIZE.labels(model=model).observe(size)
        BATCH_DURATION.labels(model=model).observe(duration)
    
    def get_metrics(self) -> tuple[bytes, str]:
        """Get Prometheus metrics as bytes and content type"""
        return generate_latest(REGISTRY), CONTENT_TYPE_LATEST


# Global metrics collector instance
metrics = MetricsCollector()


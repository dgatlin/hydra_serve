"""
HydraServe Inference Service
Main entry point for the inference engine
"""

import asyncio
import logging
import os
from contextlib import asynccontextmanager

from fastapi import FastAPI, BackgroundTasks
from fastapi.responses import StreamingResponse, Response
import uvicorn

from app.config import get_settings
from app.engine import InferenceEngine
from app.router import router
from app.telemetry import setup_telemetry
from app.metrics import metrics
from app.gpu_monitor import gpu_monitor
from fastapi.responses import Response

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s - %(name)s - %(levelname)s - %(message)s"
)
logger = logging.getLogger(__name__)

# Global engine instance
engine: InferenceEngine = None


@asynccontextmanager
async def lifespan(app: FastAPI):
    """Manage application lifecycle"""
    global engine
    
    settings = get_settings()
    logger.info("Starting HydraServe Inference Engine...")
    
    # Initialize telemetry
    setup_telemetry(settings)
    
    # Initialize GPU monitoring
    node_name = os.getenv("HOSTNAME", "unknown")
    metrics.set_node_name(node_name)
    
    if gpu_monitor.initialized:
        metrics.set_gpu_count(gpu_monitor.get_gpu_count())
        logger.info(f"GPU monitoring active for {gpu_monitor.get_gpu_count()} GPU(s)")
    
    # Start background task to update GPU metrics
    asyncio.create_task(update_gpu_metrics_loop())
    
    # Initialize inference engine
    engine = InferenceEngine(settings)
    await engine.initialize()
    
    # Store engine in app state
    app.state.engine = engine
    
    logger.info(f"Inference engine ready (backend: {settings.backend})")
    
    yield
    
    # Cleanup
    logger.info("Shutting down inference engine...")
    await engine.shutdown()
    gpu_monitor.shutdown()


# Create FastAPI app
app = FastAPI(
    title="HydraServe Inference Service",
    description="Distributed LLM inference with vLLM and PEFT support",
    version="1.0.0",
    lifespan=lifespan
)

# Include routers
app.include_router(router, prefix="/v1")


@app.get("/health")
async def health_check():
    """Health check endpoint"""
    return {"status": "healthy"}


@app.get("/ready")
async def ready_check():
    """Readiness check endpoint"""
    if engine and engine.is_ready():
        return {"status": "ready"}
    return {"status": "not ready"}, 503


@app.get("/metrics")
async def prometheus_metrics():
    """Prometheus metrics endpoint"""
    metrics_data, content_type = metrics.get_metrics()
    return Response(content=metrics_data, media_type=content_type)


async def update_gpu_metrics_loop():
    """Background task to periodically update GPU metrics"""
    while True:
        try:
            if gpu_monitor.initialized:
                for gpu_id, gpu_metrics in gpu_monitor.get_all_gpu_metrics().items():
                    metrics.update_gpu_metrics(
                        gpu_id=gpu_metrics['gpu_id'],
                        memory_used=gpu_metrics['memory_used'],
                        memory_total=gpu_metrics['memory_total'],
                        utilization=gpu_metrics['utilization_gpu'],
                        temperature=gpu_metrics['temperature']
                    )
            await asyncio.sleep(5)  # Update every 5 seconds
        except Exception as e:
            logger.error(f"Error updating GPU metrics: {e}")
            await asyncio.sleep(5)


if __name__ == "__main__":
    settings = get_settings()
    
    uvicorn.run(
        "main:app",
        host="0.0.0.0",
        port=settings.port,
        log_level=settings.log_level.lower(),
        reload=settings.debug
    )


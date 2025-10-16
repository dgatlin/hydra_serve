"""
HydraServe Inference Service
Main entry point for the inference engine
"""

import asyncio
import logging
from contextlib import asynccontextmanager

from fastapi import FastAPI
from fastapi.responses import StreamingResponse
import uvicorn

from app.config import get_settings
from app.engine import InferenceEngine
from app.router import router
from app.telemetry import setup_telemetry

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


if __name__ == "__main__":
    settings = get_settings()
    
    uvicorn.run(
        "main:app",
        host="0.0.0.0",
        port=settings.port,
        log_level=settings.log_level.lower(),
        reload=settings.debug
    )


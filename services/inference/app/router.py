"""FastAPI routes for inference service"""

import logging
from typing import List

from fastapi import APIRouter, HTTPException, Request
from fastapi.responses import StreamingResponse

from app.models import (
    GenerateRequest,
    GenerateResponse,
    ChatRequest,
    ModelInfo,
    LoadModelRequest,
    LoadAdapterRequest
)

logger = logging.getLogger(__name__)

router = APIRouter()


@router.post("/generate", response_model=GenerateResponse)
async def generate(request_data: GenerateRequest, req: Request):
    """Generate text completion"""
    engine = req.app.state.engine
    
    if not engine.is_ready():
        raise HTTPException(status_code=503, detail="Engine not ready")
    
    try:
        # For non-streaming, collect all responses
        if not request_data.stream:
            result = None
            async for response in engine.generate(request_data):
                result = response
            return result
        
        # For streaming, return StreamingResponse
        async def generate_stream():
            async for response in engine.generate(request_data):
                yield response.model_dump_json() + "\n"
        
        return StreamingResponse(
            generate_stream(),
            media_type="application/x-ndjson"
        )
    
    except Exception as e:
        logger.error(f"Generation error: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/chat")
async def chat(request_data: ChatRequest, req: Request):
    """Chat completion (converts messages to prompt)"""
    engine = req.app.state.engine
    
    if not engine.is_ready():
        raise HTTPException(status_code=503, detail="Engine not ready")
    
    # Convert chat messages to prompt
    prompt = "\n".join([
        f"{msg.role}: {msg.content}"
        for msg in request_data.messages
    ])
    
    # Create generate request
    gen_request = GenerateRequest(
        model=request_data.model,
        prompt=prompt,
        max_tokens=request_data.max_tokens,
        temperature=request_data.temperature,
        top_p=request_data.top_p,
        stream=request_data.stream,
        adapter=request_data.adapter
    )
    
    try:
        if not request_data.stream:
            result = None
            async for response in engine.generate(gen_request):
                result = response
            return result
        
        async def chat_stream():
            async for response in engine.generate(gen_request):
                yield response.model_dump_json() + "\n"
        
        return StreamingResponse(
            chat_stream(),
            media_type="application/x-ndjson"
        )
    
    except Exception as e:
        logger.error(f"Chat error: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.get("/models", response_model=List[str])
async def list_models(req: Request):
    """List loaded models"""
    engine = req.app.state.engine
    return engine.get_loaded_models()


@router.post("/models/load")
async def load_model(request_data: LoadModelRequest, req: Request):
    """Load a model"""
    engine = req.app.state.engine
    
    success = await engine.load_model(request_data.model_name)
    
    if not success:
        raise HTTPException(status_code=500, detail="Failed to load model")
    
    return {"status": "success", "model": request_data.model_name}


@router.post("/models/unload")
async def unload_model(model_name: str, req: Request):
    """Unload a model"""
    engine = req.app.state.engine
    
    success = await engine.unload_model(model_name)
    
    if not success:
        raise HTTPException(status_code=500, detail="Failed to unload model")
    
    return {"status": "success", "model": model_name}


@router.post("/adapters/load")
async def load_adapter(request_data: LoadAdapterRequest, req: Request):
    """Load a LoRA adapter"""
    engine = req.app.state.engine
    
    success = await engine.load_adapter(
        request_data.model_name,
        request_data.adapter_name,
        request_data.adapter_path
    )
    
    if not success:
        raise HTTPException(status_code=500, detail="Failed to load adapter")
    
    return {
        "status": "success",
        "adapter": request_data.adapter_name,
        "model": request_data.model_name
    }


@router.get("/adapters", response_model=List[str])
async def list_adapters(req: Request):
    """List loaded adapters"""
    engine = req.app.state.engine
    return engine.get_loaded_adapters()


@router.get("/metrics")
async def get_metrics(req: Request):
    """Get engine metrics"""
    engine = req.app.state.engine
    return engine.get_metrics()


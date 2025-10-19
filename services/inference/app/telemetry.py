"""OpenTelemetry setup"""

import logging

from app.config import Settings

logger = logging.getLogger(__name__)


def setup_telemetry(settings: Settings):
    """Setup OpenTelemetry tracing"""
    if not settings.telemetry_enabled:
        logger.info("Telemetry disabled")
        return
    
    try:
        # Try to import OpenTelemetry
        from opentelemetry import trace
        from opentelemetry.sdk.trace import TracerProvider
        from opentelemetry.sdk.trace.export import BatchSpanProcessor
        from opentelemetry.exporter.otlp.proto.grpc.trace_exporter import OTLPSpanExporter
        from opentelemetry.sdk.resources import Resource
        from opentelemetry.semconv.resource import ResourceAttributes
        
        # Create resource
        resource = Resource(attributes={
            ResourceAttributes.SERVICE_NAME: settings.service_name,
            ResourceAttributes.SERVICE_VERSION: "1.0.0",
        })
        
        # Create tracer provider
        provider = TracerProvider(resource=resource)
        
        # Create OTLP exporter
        otlp_exporter = OTLPSpanExporter(
            endpoint=settings.otlp_endpoint,
            insecure=True
        )
        
        # Add span processor
        provider.add_span_processor(BatchSpanProcessor(otlp_exporter))
        
        # Set global tracer provider
        trace.set_tracer_provider(provider)
        
        logger.info(f"Telemetry initialized (endpoint: {settings.otlp_endpoint})")
    
    except ImportError:
        logger.warning("OpenTelemetry not installed, telemetry disabled")
    except Exception as e:
        logger.error(f"Failed to initialize telemetry: {e}")


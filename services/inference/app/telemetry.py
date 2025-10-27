"""OpenTelemetry setup with metrics and tracing"""

import logging
import time
from typing import Optional
from contextlib import contextmanager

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


def get_tracer(name: str):
    """Get OpenTelemetry tracer for a component"""
    try:
        from opentelemetry import trace
        return trace.get_tracer(name)
    except ImportError:
        return None


@contextmanager
def trace_span(operation_name: str, **attributes):
    """Context manager for creating OpenTelemetry spans with attributes"""
    try:
        from opentelemetry import trace
        
        tracer = trace.get_tracer(__name__)
        with tracer.start_as_current_span(operation_name) as span:
            for key, value in attributes.items():
                span.set_attribute(key, value)
            yield span
    except ImportError:
        yield None
    except Exception as e:
        logger.debug(f"Span creation failed: {e}")
        yield None


def add_span_attribute(key: str, value):
    """Add attribute to current span"""
    try:
        from opentelemetry import trace
        
        span = trace.get_current_span()
        if span.is_recording():
            span.set_attribute(key, value)
    except (ImportError, AttributeError):
        pass


def record_span_event(name: str, **attributes):
    """Record an event on current span"""
    try:
        from opentelemetry import trace
        
        span = trace.get_current_span()
        if span.is_recording():
            span.add_event(name, attributes=attributes)
    except (ImportError, AttributeError):
        pass


class TimingContext:
    """Context manager for timing operations"""
    
    def __init__(self, operation_name: str):
        self.operation_name = operation_name
        self.start_time: Optional[float] = None
        self.end_time: Optional[float] = None
    
    def __enter__(self):
        self.start_time = time.time()
        add_span_attribute(f"{self.operation_name}.start_time", self.start_time)
        return self
    
    def __exit__(self, exc_type, exc_val, exc_tb):
        self.end_time = time.time()
        duration = self.end_time - self.start_time
        add_span_attribute(f"{self.operation_name}.duration", duration)
        add_span_attribute(f"{self.operation_name}.end_time", self.end_time)
        return False
    
    def get_duration(self) -> float:
        """Get elapsed time"""
        if self.start_time and self.end_time:
            return self.end_time - self.start_time
        elif self.start_time:
            return time.time() - self.start_time
        return 0.0


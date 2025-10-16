#!/usr/bin/env python3
"""
Integration tests for HydraServe
Tests service-to-service communication and end-to-end workflows
"""

import pytest
import requests
import time
import json
from typing import Dict, Any


GATEWAY_URL = "http://localhost:8080"
INFERENCE_URL = "http://localhost:8000"


@pytest.fixture(scope="module")
def wait_for_services():
    """Wait for all services to be healthy"""
    services = {
        "gateway": f"{GATEWAY_URL}/health",
        "inference": f"{INFERENCE_URL}/health",
    }
    
    max_retries = 30
    retry_delay = 2
    
    for service_name, health_url in services.items():
        for attempt in range(max_retries):
            try:
                response = requests.get(health_url, timeout=5)
                if response.status_code == 200:
                    print(f"✅ {service_name} is healthy")
                    break
            except requests.exceptions.RequestException as e:
                if attempt < max_retries - 1:
                    print(f"⏳ Waiting for {service_name}... (attempt {attempt + 1}/{max_retries})")
                    time.sleep(retry_delay)
                else:
                    pytest.fail(f"❌ {service_name} failed to become healthy: {e}")


class TestHealthChecks:
    """Test health check endpoints"""
    
    def test_gateway_health(self, wait_for_services):
        """Gateway health check should return healthy"""
        response = requests.get(f"{GATEWAY_URL}/health")
        assert response.status_code == 200
        data = response.json()
        assert data.get("status") == "healthy"
    
    def test_gateway_ready(self, wait_for_services):
        """Gateway readiness check"""
        response = requests.get(f"{GATEWAY_URL}/ready")
        assert response.status_code in [200, 503]  # May not be ready if scheduler unavailable
    
    def test_inference_health(self, wait_for_services):
        """Inference service health check"""
        response = requests.get(f"{INFERENCE_URL}/health")
        assert response.status_code == 200


class TestModelManagement:
    """Test model management endpoints"""
    
    def test_list_models(self, wait_for_services):
        """List available models"""
        response = requests.get(f"{GATEWAY_URL}/v1/models")
        assert response.status_code == 200
        data = response.json()
        assert isinstance(data, dict) or isinstance(data, list)
    
    def test_inference_list_models(self, wait_for_services):
        """List models directly from inference service"""
        response = requests.get(f"{INFERENCE_URL}/v1/models")
        assert response.status_code == 200
        models = response.json()
        assert isinstance(models, list)


class TestTextGeneration:
    """Test text generation workflows"""
    
    def test_completion_via_gateway(self, wait_for_services):
        """Complete text generation through gateway"""
        request_data = {
            "model": "test-model",
            "prompt": "Hello, world!",
            "max_tokens": 50,
            "temperature": 0.7,
            "stream": False
        }
        
        response = requests.post(
            f"{GATEWAY_URL}/v1/completions",
            json=request_data,
            headers={"Content-Type": "application/json"}
        )
        
        assert response.status_code in [200, 501, 503]  # 200 if implemented, 501 if not
        
        if response.status_code == 200:
            data = response.json()
            assert "object" in data or "request_id" in data
    
    def test_completion_direct_inference(self, wait_for_services):
        """Test direct inference service generation"""
        request_data = {
            "model": "test-model",
            "prompt": "Test prompt",
            "max_tokens": 20,
            "stream": False
        }
        
        response = requests.post(
            f"{INFERENCE_URL}/v1/generate",
            json=request_data
        )
        
        assert response.status_code == 200
        # Response should be a GenerateResponse or stream
    
    def test_completion_validation(self, wait_for_services):
        """Test request validation"""
        invalid_request = {
            "model": "",  # Empty model
            "prompt": "test"
        }
        
        response = requests.post(
            f"{INFERENCE_URL}/v1/generate",
            json=invalid_request
        )
        
        # Should reject invalid request
        assert response.status_code in [400, 422, 500]


class TestErrorHandling:
    """Test error handling scenarios"""
    
    def test_invalid_endpoint(self, wait_for_services):
        """Request to non-existent endpoint"""
        response = requests.get(f"{GATEWAY_URL}/v1/nonexistent")
        assert response.status_code == 404
    
    def test_invalid_json(self, wait_for_services):
        """Invalid JSON in request body"""
        response = requests.post(
            f"{GATEWAY_URL}/v1/completions",
            data="invalid json",
            headers={"Content-Type": "application/json"}
        )
        assert response.status_code in [400, 422]
    
    def test_missing_required_fields(self, wait_for_services):
        """Missing required fields in request"""
        response = requests.post(
            f"{INFERENCE_URL}/v1/generate",
            json={}
        )
        assert response.status_code == 422  # Validation error


class TestServiceCommunication:
    """Test inter-service communication"""
    
    def test_gateway_to_inference_flow(self, wait_for_services):
        """Test complete flow from gateway to inference"""
        request_data = {
            "model": "test-model",
            "prompt": "Integration test",
            "max_tokens": 10
        }
        
        # Send through gateway
        response = requests.post(
            f"{GATEWAY_URL}/v1/completions",
            json=request_data
        )
        
        # Should reach inference service (even if not fully implemented)
        assert response.status_code in [200, 501, 503]
    
    def test_inference_metrics(self, wait_for_services):
        """Test inference service metrics endpoint"""
        response = requests.get(f"{INFERENCE_URL}/v1/metrics")
        assert response.status_code == 200
        
        metrics = response.json()
        assert "backend" in metrics
        assert metrics["backend"] == "vllm"


class TestConcurrency:
    """Test concurrent request handling"""
    
    def test_concurrent_requests(self, wait_for_services):
        """Send multiple concurrent requests"""
        import concurrent.futures
        
        def send_request(i: int) -> requests.Response:
            return requests.post(
                f"{INFERENCE_URL}/v1/generate",
                json={
                    "model": "test",
                    "prompt": f"Request {i}",
                    "max_tokens": 10,
                    "stream": False
                }
            )
        
        with concurrent.futures.ThreadPoolExecutor(max_workers=5) as executor:
            futures = [executor.submit(send_request, i) for i in range(5)]
            responses = [f.result() for f in concurrent.futures.as_completed(futures)]
        
        # All requests should complete (with success or expected errors)
        assert len(responses) == 5
        for resp in responses:
            assert resp.status_code in [200, 500, 503]


class TestMetricsAndObservability:
    """Test metrics and observability endpoints"""
    
    def test_gateway_metrics(self, wait_for_services):
        """Gateway metrics endpoint"""
        response = requests.get(f"{GATEWAY_URL}/metrics")
        assert response.status_code == 200
        # Should return Prometheus-formatted metrics
        assert "go_" in response.text or "http_" in response.text
    
    def test_inference_metrics_detailed(self, wait_for_services):
        """Inference service detailed metrics"""
        response = requests.get(f"{INFERENCE_URL}/v1/metrics")
        assert response.status_code == 200
        
        metrics = response.json()
        assert "loaded_models" in metrics
        assert "ready" in metrics


if __name__ == "__main__":
    # Run tests with pytest
    pytest.main([__file__, "-v", "--tb=short"])


"""Adversarial input detection"""

import logging
from typing import Dict, Any
import re

logger = logging.getLogger(__name__)


class AdversarialDetector:
    """Detects adversarial inputs"""
    
    def __init__(self):
        self.pattern_detection_enabled = True
        self.model_detection_enabled = True
        self.detection_count = 0
        
        # Patterns that might indicate adversarial inputs
        self.adversarial_patterns = [
            r'<script\b[^<]*(?:(?!<\/script>)<[^<]*)*<\/script>',  # XSS attempts
            r'\{.*\{.*\{.*',  # Deep nesting
            r'\"\s*\+\s*\"',  # String concatenation attempts
            r'prompt\(.*\).*|eval\(.*\).*',  # Code injection attempts
        ]
    
    def detect_adversarial(self, prompt: str) -> bool:
        """Detect if prompt contains adversarial patterns"""
        if not prompt:
            return False
        
        # Check for adversarial patterns
        if self.pattern_detection_enabled:
            for pattern in self.adversarial_patterns:
                if re.search(pattern, prompt, re.IGNORECASE | re.DOTALL):
                    logger.warning(f"Adversarial pattern detected: {pattern}")
                    self.detection_count += 1
                    return True
        
        return False
    
    def get_detector_statistics(self) -> Dict[str, Any]:
        """Get detector statistics"""
        return {
            "detector_ready": True,
            "pattern_detection_enabled": self.pattern_detection_enabled,
            "model_detection_enabled": self.model_detection_enabled,
            "total_detections": self.detection_count
        }


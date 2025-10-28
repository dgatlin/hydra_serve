"""Data quality monitoring"""

import logging
from typing import Dict, Any, List

logger = logging.getLogger(__name__)


class DataQualityMonitor:
    """Monitors data quality of inference requests"""
    
    def __init__(self):
        self.checks_enabled = True
        self.issues_detected = 0
    
    def check_quality(self, data: Dict[str, Any]) -> List[str]:
        """Check data quality and return list of issues"""
        issues = []
        
        if not self.checks_enabled:
            return issues
        
        # Check prompt quality
        prompt = data.get('prompt', '')
        if not prompt or len(prompt.strip()) == 0:
            issues.append("Empty prompt")
        
        if len(prompt) > 10000:
            issues.append("Prompt too long")
        
        # Check parameter ranges
        temperature = data.get('temperature', 0.7)
        if temperature < 0 or temperature > 2:
            issues.append(f"Temperature out of range: {temperature}")
        
        max_tokens = data.get('max_tokens', 0)
        if max_tokens <= 0 or max_tokens > 10000:
            issues.append(f"Invalid max_tokens: {max_tokens}")
        
        # Check for suspicious content
        if self._contains_suspicious_content(prompt):
            issues.append("Suspicious content detected")
        
        if issues:
            self.issues_detected += 1
        
        return issues
    
    def _contains_suspicious_content(self, text: str) -> bool:
        """Check for suspicious content patterns"""
        suspicious_patterns = [
            'system', 'os', 'exec', 'eval', 'subprocess',
            'import', '__import__', 'globals', 'locals'
        ]
        
        text_lower = text.lower()
        for pattern in suspicious_patterns:
            if pattern in text_lower:
                return True
        
        return False
    
    def get_quality_statistics(self) -> Dict[str, Any]:
        """Get quality monitoring statistics"""
        return {
            "checks_enabled": self.checks_enabled,
            "issues_detected": self.issues_detected
        }


"""Security monitoring coordinator"""

import logging
from typing import Dict, Any, List, Optional
from datetime import datetime
from dataclasses import dataclass

from app.security.drift_detector import DriftDetector
from app.security.outlier_detector import OutlierDetector
from app.security.adversarial_detector import AdversarialDetector
from app.security.data_quality_monitor import DataQualityMonitor

logger = logging.getLogger(__name__)


@dataclass
class SecurityAlert:
    """Security alert data class"""
    alert_id: str
    alert_type: str
    severity: str  # low, medium, high, critical
    message: str
    timestamp: datetime
    model_name: str
    request_id: str
    details: Optional[Dict[str, Any]] = None
    recommendations: Optional[List[str]] = None


class SecurityMonitor:
    """Main security monitoring coordinator"""
    
    def __init__(self, config: Optional[Dict[str, Any]] = None):
        self.config = config or {}
        self.enabled = self.config.get('enabled', True)
        
        # Initialize detectors
        self.drift_detector = DriftDetector(
            baseline_samples=self.config.get('baseline_samples', 100)
        )
        self.outlier_detector = OutlierDetector(
            baseline_samples=self.config.get('baseline_samples', 100)
        )
        self.adversarial_detector = AdversarialDetector()
        self.data_quality_monitor = DataQualityMonitor()
        
        # Alert storage
        self.alerts: List[SecurityAlert] = []
        self.max_alerts = 1000
    
    async def initialize(self):
        """Initialize security monitoring"""
        if not self.enabled:
            logger.info("Security monitoring disabled")
            return
        
        logger.info("Security monitoring initialized")
    
    async def shutdown(self):
        """Shutdown security monitoring"""
        logger.info("Security monitoring shutdown")
    
    async def monitor_inference_request(
        self, 
        data: Dict[str, Any], 
        model_name: str,
        request_id: str
    ) -> List[SecurityAlert]:
        """Monitor an inference request for security issues"""
        alerts = []
        
        if not self.enabled:
            return alerts
        
        # Extract prompt for analysis
        prompt = data.get('prompt', '')
        
        # 1. Check for adversarial inputs
        if self.adversarial_detector.detect_adversarial(prompt):
            alert = SecurityAlert(
                alert_id=f"{request_id}-adversarial",
                alert_type="adversarial_input",
                severity="high",
                message="Potential adversarial input detected",
                timestamp=datetime.now(),
                model_name=model_name,
                request_id=request_id,
                details={"prompt": prompt[:200]},
                recommendations=["Review input for malicious patterns"]
            )
            alerts.append(alert)
        
        # 2. Check data quality
        quality_issues = self.data_quality_monitor.check_quality(data)
        if quality_issues:
            alert = SecurityAlert(
                alert_id=f"{request_id}-quality",
                alert_type="data_quality",
                severity="medium",
                message=f"Data quality issues: {', '.join(quality_issues)}",
                timestamp=datetime.now(),
                model_name=model_name,
                request_id=request_id,
                details={"issues": quality_issues}
            )
            alerts.append(alert)
        
        # 3. Detect drift
        if self.drift_detector.detect_drift(data):
            alert = SecurityAlert(
                alert_id=f"{request_id}-drift",
                alert_type="model_drift",
                severity="medium",
                message="Model drift detected in request",
                timestamp=datetime.now(),
                model_name=model_name,
                request_id=request_id
            )
            alerts.append(alert)
            self.drift_detector.drift_count += 1
        
        # 4. Detect outliers
        if self.outlier_detector.detect_outlier(data):
            alert = SecurityAlert(
                alert_id=f"{request_id}-outlier",
                alert_type="outlier",
                severity="low",
                message="Request is statistical outlier",
                timestamp=datetime.now(),
                model_name=model_name,
                request_id=request_id
            )
            alerts.append(alert)
            self.outlier_detector.outlier_count += 1
        
        # Store alerts
        for alert in alerts:
            self.alerts.append(alert)
        
        # Trim old alerts
        if len(self.alerts) > self.max_alerts:
            self.alerts = self.alerts[-self.max_alerts:]
        
        return alerts
    
    def get_security_metrics(self) -> Dict[str, Any]:
        """Get security metrics"""
        return {
            "total_alerts": len(self.alerts),
            "drift_alerts": self.drift_detector.drift_count,
            "adversarial_alerts": self.adversarial_detector.detection_count,
            "outlier_alerts": self.outlier_detector.outlier_count,
            "data_quality_alerts": self.data_quality_monitor.issues_detected,
            "false_positive_rate": 0.0  # Would need ground truth to calculate
        }
    
    def get_recent_alerts(self, limit: int = 100) -> List[SecurityAlert]:
        """Get recent security alerts"""
        return sorted(
            self.alerts, 
            key=lambda x: x.timestamp, 
            reverse=True
        )[:limit]


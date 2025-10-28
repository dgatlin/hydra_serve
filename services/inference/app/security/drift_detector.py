"""Model drift detection using statistical methods"""

import logging
from typing import List, Dict, Any, Optional
from collections import deque
import numpy as np

try:
    from alibi_detect import DriftKolmogorovSmirnov
    ALIBI_AVAILABLE = True
except ImportError:
    ALIBI_AVAILABLE = False

logger = logging.getLogger(__name__)


class DriftDetector:
    """Detects model drift in inference requests"""
    
    def __init__(self, baseline_samples: int = 100):
        self.baseline_samples = baseline_samples
        self.baseline_data: deque = deque(maxlen=baseline_samples)
        self.drift_detector: Optional[Any] = None
        self.drift_count = 0
        self.baseline_ready = False
        
        if not ALIBI_AVAILABLE:
            logger.warning("alibi-detect not available, using simple drift detection")
    
    def add_baseline_data(self, data: Dict[str, Any]):
        """Add data point to baseline"""
        # Extract numerical features
        features = self._extract_features(data)
        self.baseline_data.append(features)
        
        if len(self.baseline_data) >= self.baseline_samples:
            self.baseline_ready = True
            if ALIBI_AVAILABLE:
                self._initialize_detector()
    
    def detect_drift(self, data: Dict[str, Any]) -> bool:
        """Detect if request shows drift from baseline"""
        if not self.baseline_ready:
            return False
        
        features = self._extract_features(data)
        
        if ALIBI_AVAILABLE and self.drift_detector:
            try:
                drift_preds = self.drift_detector.predict(np.array([features]))
                return drift_preds['data']['is_drift'] == 1
            except Exception as e:
                logger.error(f"Drift detection error: {e}")
                return False
        else:
            # Simple statistical drift detection
            return self._simple_drift_detection(features)
    
    def _extract_features(self, data: Dict[str, Any]) -> List[float]:
        """Extract numerical features from data"""
        features = []
        
        # Add numeric features
        features.append(float(len(str(data.get('prompt', '')))))
        features.append(float(data.get('tokens', 0)))
        features.append(float(data.get('temperature', 0.7)))
        features.append(float(data.get('max_tokens', 100)))
        features.append(float(data.get('latency', 0)))
        
        return features
    
    def _initialize_detector(self):
        """Initialize alibi-drift detector"""
        if not ALIBI_AVAILABLE or len(self.baseline_data) < 2:
            return
        
        try:
            baseline = np.array(list(self.baseline_data))
            self.drift_detector = DriftKolmogorovSmirnov(baseline)
            logger.info("Drift detector initialized")
        except Exception as e:
            logger.error(f"Failed to initialize drift detector: {e}")
    
    def _simple_drift_detection(self, features: List[float]) -> bool:
        """Simple statistical drift detection"""
        if len(self.baseline_data) < 2:
            return False
        
        baseline = np.array(list(self.baseline_data))
        
        # Check if features deviate significantly from baseline
        for i, feature_val in enumerate(features):
            if i >= baseline.shape[1]:
                continue
            
            baseline_col = baseline[:, i]
            mean = np.mean(baseline_col)
            std = np.std(baseline_col)
            
            if std > 0:
                z_score = abs((feature_val - mean) / std)
                if z_score > 3:  # 3 sigma deviation
                    return True
        
        return False
    
    def get_drift_statistics(self) -> Dict[str, Any]:
        """Get drift detection statistics"""
        return {
            "detector_ready": self.baseline_ready,
            "baseline_samples": len(self.baseline_data),
            "drift_count": self.drift_count,
            "method": "alibi-drift" if ALIBI_AVAILABLE else "statistical"
        }


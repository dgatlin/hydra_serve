"""Outlier detection for inference requests"""

import logging
from typing import List, Dict, Any, Optional
from collections import deque
import numpy as np

logger = logging.getLogger(__name__)


class OutlierDetector:
    """Detects outliers in inference requests"""
    
    def __init__(self, baseline_samples: int = 100):
        self.baseline_samples = baseline_samples
        self.baseline_data: deque = deque(maxlen=baseline_samples)
        self.outlier_count = 0
        self.baseline_ready = False
    
    def add_baseline_data(self, data: Dict[str, Any]):
        """Add data point to baseline"""
        features = self._extract_features(data)
        self.baseline_data.append(features)
        
        if len(self.baseline_data) >= self.baseline_samples:
            self.baseline_ready = True
    
    def detect_outlier(self, data: Dict[str, Any]) -> bool:
        """Detect if request is an outlier"""
        if not self.baseline_ready:
            return False
        
        features = self._extract_features(data)
        baseline = np.array(list(self.baseline_data))
        
        # Use IQR method for outlier detection
        for i, feature_val in enumerate(features):
            if i >= baseline.shape[1]:
                continue
            
            baseline_col = baseline[:, i]
            q1 = np.percentile(baseline_col, 25)
            q3 = np.percentile(baseline_col, 75)
            iqr = q3 - q1
            
            lower_bound = q1 - 1.5 * iqr
            upper_bound = q3 + 1.5 * iqr
            
            if feature_val < lower_bound or feature_val > upper_bound:
                return True
        
        return False
    
    def _extract_features(self, data: Dict[str, Any]) -> List[float]:
        """Extract numerical features from data"""
        features = []
        features.append(float(len(str(data.get('prompt', '')))))
        features.append(float(data.get('tokens', 0)))
        features.append(float(data.get('temperature', 0.7)))
        features.append(float(data.get('latency', 0)))
        return features
    
    def get_detector_statistics(self) -> Dict[str, Any]:
        """Get detector statistics"""
        return {
            "detector_ready": self.baseline_ready,
            "baseline_samples": len(self.baseline_data),
            "outlier_count": self.outlier_count,
            "method": "iqr"
        }


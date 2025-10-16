package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ModelDeploymentSpec defines the desired state of ModelDeployment
type ModelDeploymentSpec struct {
	// Model specifies the model to deploy
	Model ModelSpec `json:"model"`
	
	// Replicas is the number of inference pods
	Replicas int32 `json:"replicas"`
	
	// Resources specifies GPU and memory requirements
	Resources ResourceRequirements `json:"resources"`
	
	// Autoscaling configuration
	Autoscaling *AutoscalingSpec `json:"autoscaling,omitempty"`
	
	// Adapters to load
	Adapters []AdapterSpec `json:"adapters,omitempty"`
}

// ModelSpec describes the model configuration
type ModelSpec struct {
	// Source: huggingface, s3, local
	Source string `json:"source"`
	
	// Name of the model
	Name string `json:"name"`
	
	// Quantization: fp16, int8, int4
	Quantization string `json:"quantization,omitempty"`
}

// ResourceRequirements specifies compute resources
type ResourceRequirements struct {
	// Number of GPUs
	GPU int32 `json:"gpu"`
	
	// Memory in Gi
	Memory string `json:"memory"`
}

// AutoscalingSpec defines autoscaling behavior
type AutoscalingSpec struct {
	Enabled     bool   `json:"enabled"`
	MinReplicas int32  `json:"minReplicas"`
	MaxReplicas int32  `json:"maxReplicas"`
	TargetUtilization int32 `json:"targetUtilization"`
}

// AdapterSpec describes a LoRA adapter
type AdapterSpec struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Scale  float64 `json:"scale,omitempty"`
}

// ModelDeploymentStatus defines the observed state of ModelDeployment
type ModelDeploymentStatus struct {
	// Conditions represent the latest available observations
	Conditions []metav1.Condition `json:"conditions,omitempty"`
	
	// Ready replicas
	ReadyReplicas int32 `json:"readyReplicas"`
	
	// Phase: Pending, Running, Failed
	Phase string `json:"phase"`
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// ModelDeployment is the Schema for the modeldeployments API
type ModelDeployment struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ModelDeploymentSpec   `json:"spec,omitempty"`
	Status ModelDeploymentStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// ModelDeploymentList contains a list of ModelDeployment
type ModelDeploymentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ModelDeployment `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ModelDeployment{}, &ModelDeploymentList{})
}


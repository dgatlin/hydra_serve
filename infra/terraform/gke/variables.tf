variable "project_id" {
  description = "GCP Project ID"
  type        = string
}

variable "region" {
  description = "GCP Region"
  type        = string
  default     = "us-central1"
}

variable "cluster_name" {
  description = "GKE Cluster Name"
  type        = string
  default     = "hydraserve"
}

variable "environment" {
  description = "Environment (dev, staging, prod)"
  type        = string
  default     = "prod"
}

# CPU Node Pool
variable "cpu_node_count" {
  description = "Initial CPU node count"
  type        = number
  default     = 3
}

variable "cpu_node_min" {
  description = "Minimum CPU nodes"
  type        = number
  default     = 2
}

variable "cpu_node_max" {
  description = "Maximum CPU nodes"
  type        = number
  default     = 10
}

variable "cpu_machine_type" {
  description = "CPU node machine type"
  type        = string
  default     = "n2-standard-4"
}

# GPU Node Pool
variable "gpu_node_count" {
  description = "Initial GPU node count"
  type        = number
  default     = 2
}

variable "gpu_node_min" {
  description = "Minimum GPU nodes"
  type        = number
  default     = 1
}

variable "gpu_node_max" {
  description = "Maximum GPU nodes"
  type        = number
  default     = 10
}

variable "gpu_machine_type" {
  description = "GPU node machine type"
  type        = string
  default     = "n1-standard-8"
}

variable "gpu_type" {
  description = "GPU type (nvidia-tesla-t4, nvidia-tesla-v100, nvidia-a100-80gb)"
  type        = string
  default     = "nvidia-tesla-t4"
}

variable "gpu_count_per_node" {
  description = "Number of GPUs per node (1, 2, 4, or 8 for multi-GPU inference)"
  type        = number
  default     = 1
}


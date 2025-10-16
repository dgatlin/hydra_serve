output "cluster_name" {
  description = "GKE Cluster Name"
  value       = google_container_cluster.hydraserve.name
}

output "cluster_endpoint" {
  description = "GKE Cluster Endpoint"
  value       = google_container_cluster.hydraserve.endpoint
  sensitive   = true
}

output "cluster_ca_certificate" {
  description = "GKE Cluster CA Certificate"
  value       = google_container_cluster.hydraserve.master_auth[0].cluster_ca_certificate
  sensitive   = true
}

output "models_bucket" {
  description = "Cloud Storage bucket for models"
  value       = google_storage_bucket.models.name
}

output "adapters_bucket" {
  description = "Cloud Storage bucket for adapters"
  value       = google_storage_bucket.adapters.name
}

output "vpc_name" {
  description = "VPC Name"
  value       = google_compute_network.vpc.name
}

output "subnet_name" {
  description = "Subnet Name"
  value       = google_compute_subnetwork.subnet.name
}

output "kubectl_config_command" {
  description = "Command to configure kubectl"
  value       = "gcloud container clusters get-credentials ${google_container_cluster.hydraserve.name} --region ${var.region} --project ${var.project_id}"
}


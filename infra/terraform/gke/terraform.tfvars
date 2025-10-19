# HydraServe GKE Configuration
# Project: gnn-attack-path-demo

project_id   = "gnn-attack-path-demo"
region       = "us-central1"
cluster_name = "hydraserve"
environment  = "dev"

# CPU Node Pool (Gateway, Scheduler, KV-Cache)
cpu_node_count   = 2
cpu_node_min     = 1
cpu_node_max     = 5
cpu_machine_type = "n2-standard-4"

# GPU Node Pool (Inference Engines)
# Min = 0 for cost savings (scales up on demand)
# For multi-GPU inference (70B+ models), set gpu_count_per_node = 4
gpu_node_count      = 0
gpu_node_min        = 0
gpu_node_max        = 3
gpu_machine_type    = "n1-standard-8"  # Use n1-standard-32 for 4+ GPUs
gpu_type            = "nvidia-tesla-t4"
gpu_count_per_node  = 1  # Set to 4 or 8 for large model inference

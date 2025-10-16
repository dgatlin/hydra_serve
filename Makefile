.PHONY: help build test clean deploy-local obs-up proto

# Default target
.DEFAULT_GOAL := help

# Colors for output
BLUE := \033[0;34m
GREEN := \033[0;32m
YELLOW := \033[1;33m
NC := \033[0m # No Color

help: ## Show this help message
	@echo "$(BLUE)HydraServe - Distributed LLM Inference Platform$(NC)"
	@echo ""
	@echo "$(GREEN)Available targets:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'

# Variables
DOCKER_REGISTRY ?= localhost:5000
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

##@ Development

proto: ## Generate gRPC code from proto files
	@echo "$(BLUE)Generating gRPC code...$(NC)"
	cd proto && ./generate.sh

build: build-gateway build-scheduler build-inference build-kvcache build-operator ## Build all services
	@echo "$(GREEN)✓ All services built$(NC)"

build-gateway: ## Build gateway service
	@echo "$(BLUE)Building gateway...$(NC)"
	cd services/gateway && go build -o bin/gateway ./cmd/gateway

build-scheduler: ## Build scheduler service
	@echo "$(BLUE)Building scheduler...$(NC)"
	cd services/scheduler && go build -o bin/scheduler ./cmd/scheduler

build-inference: ## Build inference service
	@echo "$(BLUE)Building inference service...$(NC)"
	cd services/inference && pip install -r requirements.txt

build-kvcache: ## Build KV-cache service
	@echo "$(BLUE)Building KV-cache service...$(NC)"
	cd services/kvcache && go build -o bin/kvcache ./cmd/kvcache

build-operator: ## Build Kubernetes operator
	@echo "$(BLUE)Building operator...$(NC)"
	cd operator && make build

docker-build: ## Build all Docker images
	@echo "$(BLUE)Building Docker images...$(NC)"
	docker build -t $(DOCKER_REGISTRY)/hydraserve-gateway:$(VERSION) services/gateway
	docker build -t $(DOCKER_REGISTRY)/hydraserve-scheduler:$(VERSION) services/scheduler
	docker build -t $(DOCKER_REGISTRY)/hydraserve-inference:$(VERSION) services/inference
	docker build -t $(DOCKER_REGISTRY)/hydraserve-kvcache:$(VERSION) services/kvcache
	docker build -t $(DOCKER_REGISTRY)/hydraserve-operator:$(VERSION) operator

docker-push: docker-build ## Push Docker images to registry
	@echo "$(BLUE)Pushing Docker images...$(NC)"
	docker push $(DOCKER_REGISTRY)/hydraserve-gateway:$(VERSION)
	docker push $(DOCKER_REGISTRY)/hydraserve-scheduler:$(VERSION)
	docker push $(DOCKER_REGISTRY)/hydraserve-inference:$(VERSION)
	docker push $(DOCKER_REGISTRY)/hydraserve-kvcache:$(VERSION)
	docker push $(DOCKER_REGISTRY)/hydraserve-operator:$(VERSION)

##@ Testing

test: test-gateway test-scheduler test-inference test-kvcache ## Run all unit tests
	@echo "$(GREEN)✓ All tests passed$(NC)"

test-gateway: ## Test gateway service
	@echo "$(BLUE)Testing gateway...$(NC)"
	cd services/gateway && go test ./... -v

test-scheduler: ## Test scheduler service
	@echo "$(BLUE)Testing scheduler...$(NC)"
	cd services/scheduler && go test ./... -v

test-inference: ## Test inference service
	@echo "$(BLUE)Testing inference...$(NC)"
	cd services/inference && pytest tests/ -v

test-kvcache: ## Test KV-cache service
	@echo "$(BLUE)Testing KV-cache...$(NC)"
	cd services/kvcache && go test ./... -v

test-integration: ## Run integration tests
	@echo "$(BLUE)Running integration tests...$(NC)"
	./scripts/integration-test.sh

test-load: ## Run load tests
	@echo "$(BLUE)Running load tests...$(NC)"
	./scripts/benchmark.sh

##@ Deployment

deploy-local: ## Deploy to local Kubernetes (kind/minikube)
	@echo "$(BLUE)Deploying to local Kubernetes...$(NC)"
	helm upgrade --install hydraserve infra/helm/hydraserve \
		--namespace hydraserve \
		--create-namespace \
		--set image.tag=$(VERSION) \
		--set image.pullPolicy=IfNotPresent

deploy-dev: ## Deploy to dev environment
	@echo "$(BLUE)Deploying to dev environment...$(NC)"
	helm upgrade --install hydraserve infra/helm/hydraserve \
		--namespace hydraserve-dev \
		--create-namespace \
		--values infra/helm/hydraserve/values-dev.yaml

deploy-prod: ## Deploy to production
	@echo "$(YELLOW)Deploying to production...$(NC)"
	helm upgrade --install hydraserve infra/helm/hydraserve \
		--namespace hydraserve-prod \
		--create-namespace \
		--values infra/helm/hydraserve/values-prod.yaml

undeploy: ## Remove deployment from Kubernetes
	helm uninstall hydraserve --namespace hydraserve

##@ Observability

obs-up: ## Start observability stack (Prometheus, Grafana)
	@echo "$(BLUE)Starting observability stack...$(NC)"
	docker-compose -f obs/docker-compose.yaml up -d

obs-down: ## Stop observability stack
	@echo "$(BLUE)Stopping observability stack...$(NC)"
	docker-compose -f obs/docker-compose.yaml down

obs-logs: ## Show observability stack logs
	docker-compose -f obs/docker-compose.yaml logs -f

##@ Infrastructure

infra-init: ## Initialize Terraform
	@echo "$(BLUE)Initializing Terraform...$(NC)"
	cd infra/terraform && terraform init

infra-plan: ## Plan infrastructure changes
	@echo "$(BLUE)Planning infrastructure changes...$(NC)"
	cd infra/terraform && terraform plan

infra-apply: ## Apply infrastructure changes
	@echo "$(YELLOW)Applying infrastructure changes...$(NC)"
	cd infra/terraform && terraform apply

infra-destroy: ## Destroy infrastructure
	@echo "$(YELLOW)⚠️  Destroying infrastructure...$(NC)"
	cd infra/terraform && terraform destroy

##@ Utilities

clean: ## Clean build artifacts
	@echo "$(BLUE)Cleaning build artifacts...$(NC)"
	rm -rf services/*/bin
	rm -rf operator/bin
	find . -type d -name "__pycache__" -exec rm -rf {} +
	find . -type f -name "*.pyc" -delete

fmt: ## Format code
	@echo "$(BLUE)Formatting code...$(NC)"
	cd services/gateway && go fmt ./...
	cd services/scheduler && go fmt ./...
	cd services/kvcache && go fmt ./...
	cd operator && go fmt ./...
	cd services/inference && black . && isort .

lint: ## Run linters
	@echo "$(BLUE)Running linters...$(NC)"
	cd services/gateway && golangci-lint run
	cd services/scheduler && golangci-lint run
	cd services/kvcache && golangci-lint run
	cd operator && golangci-lint run
	cd services/inference && pylint **/*.py

logs: ## Tail logs from all services
	kubectl logs -f -n hydraserve -l app.kubernetes.io/name=hydraserve --all-containers

port-forward: ## Forward ports for local development
	@echo "$(BLUE)Forwarding ports...$(NC)"
	@echo "Gateway: http://localhost:8080"
	@echo "Grafana: http://localhost:3000"
	kubectl port-forward -n hydraserve svc/gateway 8080:8080 &
	kubectl port-forward -n hydraserve svc/grafana 3000:3000 &

dev: ## Run services locally for development
	@echo "$(BLUE)Starting local development environment...$(NC)"
	./scripts/run-local.sh

benchmark: ## Run performance benchmarks
	@echo "$(BLUE)Running benchmarks...$(NC)"
	./scripts/benchmark.sh

##@ Documentation

docs: ## Generate documentation
	@echo "$(BLUE)Generating documentation...$(NC)"
	cd docs && make html

docs-serve: ## Serve documentation locally
	cd docs && python -m http.server 8000


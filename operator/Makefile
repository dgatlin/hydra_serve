# Operator Makefile

# Image URL to use all building/pushing image targets
IMG ?= hydraserve-operator:latest

.PHONY: help
help: ## Display this help
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

.PHONY: manifests
manifests: ## Generate CRD manifests
	controller-gen rbac:roleName=manager-role crd webhook paths="./..." output:crd:artifacts:config=config/crd/bases

.PHONY: generate
generate: ## Generate code
	controller-gen object:headerFile="hack/boilerplate.go.txt" paths="./..."

.PHONY: build
build: generate ## Build operator binary
	go build -o bin/manager main.go

.PHONY: run
run: manifests generate ## Run operator locally
	go run ./main.go

.PHONY: docker-build
docker-build: ## Build docker image
	docker build -t ${IMG} .

.PHONY: docker-push
docker-push: ## Push docker image
	docker push ${IMG}

.PHONY: install
install: manifests ## Install CRDs
	kubectl apply -f config/crd/bases

.PHONY: uninstall
uninstall: manifests ## Uninstall CRDs
	kubectl delete -f config/crd/bases

.PHONY: deploy
deploy: manifests ## Deploy operator to cluster
	cd config/manager && kustomize edit set image controller=${IMG}
	kustomize build config/default | kubectl apply -f -

.PHONY: undeploy
undeploy: ## Undeploy operator from cluster
	kustomize build config/default | kubectl delete -f -


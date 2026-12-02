IMG ?= ghcr.io/rbrtbnfgl/example-operator:latest
LOCALBIN ?= $(shell pwd)/bin
CONTROLLER_GEN ?= $(LOCALBIN)/controller-gen
CONTROLLER_GEN_VERSION ?= v0.16.5

.PHONY: help
help: ## Show targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  %-16s %s\n",$$1,$$2}'

$(CONTROLLER_GEN):
	GOBIN=$(LOCALBIN) go install sigs.k8s.io/controller-tools/cmd/controller-gen@$(CONTROLLER_GEN_VERSION)

.PHONY: generate
generate: $(CONTROLLER_GEN) ## Generate DeepCopy code
	$(CONTROLLER_GEN) object paths="./api/..."

.PHONY: manifests
manifests: $(CONTROLLER_GEN) ## Generate CRD and RBAC manifests
	$(CONTROLLER_GEN) crd rbac:roleName=manager-role paths="./..." \
	    output:crd:artifacts:config=config/crd/bases \
	    output:rbac:artifacts:config=config/rbac

.PHONY: fmt vet test build run
fmt: ## go fmt
	go fmt ./...
vet: ## go vet
	go vet ./...
test: generate manifests ## Run unit tests
	go test ./... -coverprofile cover.out
build: generate manifests ## Build manager binary
	go build -o bin/manager ./cmd
run: generate manifests ## Run against the current kubeconfig context
	go run ./cmd

.PHONY: docker-build docker-push
docker-build: ## Build image
	docker build -t $(IMG) .
docker-push: ## Push image
	docker push $(IMG)

.PHONY: install uninstall deploy undeploy
install: manifests ## Install CRDs into the cluster
	kubectl apply -k config/crd
uninstall: ## Remove CRDs
	kubectl delete -k config/crd
deploy: manifests ## Deploy the operator
	cd config/manager && kustomize edit set image controller=$(IMG)
	kubectl apply -k config/default
undeploy: ## Remove the operator
	kubectl delete -k config/default

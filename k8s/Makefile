SHELL := /bin/bash
.DEFAULT_GOAL := help

ENV ?= kind
NAMESPACE ?= ticket-date-$(ENV)
CLUSTER_NAME ?= ticket-date
IMAGE_TAG ?=
IMAGE_REPO_PREFIX ?= tranvinhhien1912/ticket-date-
CHART := ./charts/ticket-service
SERVICES := gateway user-service event-service inventory-service order-service payment-service

.PHONY: help ingress-install init-secrets apply-secrets deploy-svc deploy-all \
	restart-svc restart-all build-load-svc build-load lint template status logs uninstall-all

help: ## Show available targets
	@echo "Usage: make -C k8s <target> [ENV=kind|aws-eks|azure-aks] [NAMESPACE=...] [SVC=...]"
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-18s %s\n", $$1, $$2}'

ingress-install: ## Install NGINX Ingress Controller for KinD
	kubectl apply -f https://kind.sigs.k8s.io/examples/ingress/deploy-ingress-nginx.yaml
	kubectl wait --namespace ingress-nginx \
		--for=condition=ready pod \
		--selector=app.kubernetes.io/component=controller \
		--timeout=180s

init-secrets: ## Generate *.env.secret.k8s.yaml from *.example (auto-detects KinD gateway IP)
	@host_ip="$(HOST_IP)"; \
	if [ -z "$$host_ip" ] && [ "$(ENV)" = "kind" ]; then \
		host_ip=$$(docker network inspect kind -f '{{(index .IPAM.Config 0).Gateway}}' 2>/dev/null || true); \
	fi; \
	if [ -z "$$host_ip" ] && [ "$(ENV)" = "kind" ]; then \
		echo "ERROR: Could not auto-detect KinD Docker gateway IP. Run: make -C k8s init-secrets HOST_IP=<ubuntu-ip>"; \
		exit 1; \
	fi; \
	shopt -s nullglob; \
	examples=(secrets/$(ENV)/*.env.secret.k8s.yaml.example); \
	if [ $${#examples[@]} -eq 0 ]; then \
		echo "No secret examples found in secrets/$(ENV)/"; \
		exit 1; \
	fi; \
	for src in "$${examples[@]}"; do \
		dst="$${src%.example}"; \
		if [ -f "$$dst" ] && [ "$(FORCE)" != "1" ]; then \
			echo "Skip existing $$dst (pass FORCE=1 to overwrite)"; \
			continue; \
		fi; \
		sed -e "s/__HOST_IP__/$$host_ip/g" -e "s/namespace: ticket-date-kind/namespace: $(NAMESPACE)/g" "$$src" > "$$dst"; \
		echo "Generated $$dst (HOST_IP=$$host_ip, namespace=$(NAMESPACE))"; \
	done

apply-secrets: ## Apply all *.env.secret.k8s.yaml in secrets/$(ENV) to $(NAMESPACE)
	kubectl create namespace $(NAMESPACE) --dry-run=client -o yaml | kubectl apply -f -
	@shopt -s nullglob; \
	files=(secrets/$(ENV)/*.env.secret.k8s.yaml); \
	if [ $${#files[@]} -eq 0 ]; then \
		echo "ERROR: No *.env.secret.k8s.yaml found in secrets/$(ENV)/. Run 'make -C k8s init-secrets ENV=$(ENV)' first."; \
		exit 1; \
	fi; \
	for f in "$${files[@]}"; do \
		kubectl apply -n $(NAMESPACE) -f "$$f"; \
	done

deploy-svc: ## Deploy or upgrade one service (requires SVC=<name>)
	@if [ -z "$(SVC)" ]; then echo "ERROR: Pass SVC=<service-name>"; exit 1; fi
	@extra=""; \
	if [ -f "values/$(ENV)/$(SVC).yaml" ]; then \
		extra="-f values/$(ENV)/$(SVC).yaml"; \
	fi; \
	tag_arg=""; \
	if [ -n "$(IMAGE_TAG)" ]; then \
		tag_arg="--set image.tag=$(IMAGE_TAG)"; \
	fi; \
	helm upgrade --install $(SVC) $(CHART) \
		-n $(NAMESPACE) --create-namespace \
		-f values/base/$(SVC).yaml \
		-f values/$(ENV)/_common.yaml \
		$$extra \
		$$tag_arg

deploy-all: ## Deploy or upgrade all 6 backend services
	@for svc in $(SERVICES); do \
		echo "=== Deploying $$svc (ENV=$(ENV), NAMESPACE=$(NAMESPACE)) ==="; \
		$(MAKE) --no-print-directory deploy-svc SVC="$$svc" ENV="$(ENV)" NAMESPACE="$(NAMESPACE)" IMAGE_TAG="$(IMAGE_TAG)"; \
	done

restart-svc: ## Rollout restart one service Deployment (requires SVC=<name>)
	@if [ -z "$(SVC)" ]; then echo "ERROR: Pass SVC=<service-name>"; exit 1; fi
	kubectl rollout restart deployment/$(SVC) -n $(NAMESPACE)
	kubectl rollout status deployment/$(SVC) -n $(NAMESPACE) --timeout=120s

restart-all: ## Rollout restart all 6 service Deployments (use after updating Secrets)
	@for svc in $(SERVICES); do \
		kubectl rollout restart deployment/$$svc -n $(NAMESPACE); \
	done
	@for svc in $(SERVICES); do \
		kubectl rollout status deployment/$$svc -n $(NAMESPACE) --timeout=120s; \
	done

build-load-svc: ## Build local Docker image for SVC and load into KinD cluster
	@if [ -z "$(SVC)" ]; then echo "ERROR: Pass SVC=<service-name>"; exit 1; fi
	@local_tag="$(IMAGE_TAG)"; \
	if [ -z "$$local_tag" ]; then local_tag="local"; fi; \
	docker build -f ../be/$(SVC)/Dockerfile -t $(IMAGE_REPO_PREFIX)$(SVC):$$local_tag ../be; \
	kind load docker-image $(IMAGE_REPO_PREFIX)$(SVC):$$local_tag --name $(CLUSTER_NAME); \
	echo "Deploy local image with: make -C k8s deploy-svc SVC=$(SVC) ENV=kind IMAGE_TAG=$$local_tag"

build-load: ## Build all 6 backend images locally and load into KinD cluster
	@for svc in $(SERVICES); do \
		echo "=== Building & loading $$svc ==="; \
		$(MAKE) --no-print-directory build-load-svc SVC="$$svc" IMAGE_TAG="$(IMAGE_TAG)" CLUSTER_NAME="$(CLUSTER_NAME)"; \
	done

lint: ## Lint the reusable Helm chart
	helm lint $(CHART) -f values/base/gateway.yaml -f values/kind/_common.yaml -f values/kind/gateway.yaml
	helm lint $(CHART) -f values/base/order-service.yaml -f values/kind/_common.yaml

template: ## Render Helm manifests locally for all services (dry-run)
	@for svc in $(SERVICES); do \
		echo "=== Rendering $$svc (ENV=$(ENV)) ==="; \
		extra=""; \
		if [ -f "values/$(ENV)/$$svc.yaml" ]; then \
			extra="-f values/$(ENV)/$$svc.yaml"; \
		fi; \
		helm template $$svc $(CHART) \
			-n $(NAMESPACE) \
			-f values/base/$$svc.yaml \
			-f values/$(ENV)/_common.yaml \
			$$extra > /dev/null; \
	done
	@echo "All $(ENV) templates rendered cleanly."

status: ## Show pods, deployments, services, ingress, and secrets in $(NAMESPACE)
	kubectl get deploy,pods,svc,ingress,secrets -n $(NAMESPACE)

logs: ## Tail logs for one service (requires SVC=<name>)
	@if [ -z "$(SVC)" ]; then echo "ERROR: Pass SVC=<service-name>"; exit 1; fi
	kubectl logs -n $(NAMESPACE) -l app.kubernetes.io/instance=$(SVC) -f --tail=100

uninstall-all: ## Uninstall all 6 Helm releases from $(NAMESPACE)
	@for svc in $(SERVICES); do \
		helm uninstall $$svc -n $(NAMESPACE) || true; \
	done

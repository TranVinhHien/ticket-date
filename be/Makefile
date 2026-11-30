REGISTRY ?= ticket-date
IMAGE_TAG ?= latest
DOCKER ?= docker
DOCKER_ARGS ?=
SERVICE ?=

SERVICES := gateway user-service event-service inventory-service order-service
BUILD_TARGETS := $(addprefix build-,$(SERVICES))
PUSH_TARGETS := $(addprefix push-,$(SERVICES))

.PHONY: help \
	run-gateway run-user run-event run-inventory run-order run-all \
	build build-all $(BUILD_TARGETS) \
	build-user build-event build-inventory build-order \
	push-all $(PUSH_TARGETS) \
	clean-images

help:
	@echo "Usage:"
	@echo "  make build-<service>                  Build Docker image for one service"
	@echo "  make build SERVICE=<service>          Build Docker image by SERVICE name"
	@echo "  make build-all                        Build Docker images for all services"
	@echo "  make push-<service> / make push-all   Push Docker image(s) to registry"
	@echo "  make clean-images                     Remove local service Docker images"
	@echo "  make run-<service> / make run-all     Run service(s) locally with Go"
	@echo ""
	@echo "Services: $(SERVICES)"
	@echo "Variables: REGISTRY=$(REGISTRY) IMAGE_TAG=$(IMAGE_TAG)"

# ==============================================================================
# Docker Build & Push
# ==============================================================================
build:
	@if [ -z "$(SERVICE)" ]; then \
		echo "Error: SERVICE is required (e.g. make build SERVICE=gateway)"; \
		echo "Available services: $(SERVICES)"; \
		exit 1; \
	fi
	@$(MAKE) build-$(SERVICE)

$(BUILD_TARGETS): build-%:
	$(DOCKER) build $(DOCKER_ARGS) -f $*/Dockerfile -t $(REGISTRY)/$*:$(IMAGE_TAG) .

build-user: build-user-service
build-event: build-event-service
build-inventory: build-inventory-service
build-order: build-order-service

build-all: $(BUILD_TARGETS)

$(PUSH_TARGETS): push-%:
	$(DOCKER) push $(REGISTRY)/$*:$(IMAGE_TAG)

push-all: $(PUSH_TARGETS)

clean-images:
	@for svc in $(SERVICES); do \
		$(DOCKER) rmi -f $(REGISTRY)/$$svc:$(IMAGE_TAG) 2>/dev/null || true; \
	done

# ==============================================================================
# Local Go Run
# ==============================================================================
run-gateway:
	cd gateway && go run server/main.go

run-user:
	cd user-service && go run server/main.go

run-event:
	cd event-service && go run server/main.go

run-inventory:
	cd inventory-service && go run server/main.go

run-order:
	cd order-service && go run server/main.go

run-all: run-order run-inventory run-event run-user run-gateway

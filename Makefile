# ====================================================================================
# provider-openmeteo
#
# Deviation from crossplane/provider-template: the upstream template drives
# everything through the crossplane/build git submodule (makelib). This
# repository lives inside the homeplane mono-repo, so it uses a small
# self-contained Makefile with the same entry points (reviewable, generate,
# lint, test, build, xpkg.build).

PROJECT_NAME := provider-openmeteo
VERSION ?= v0.1.0

GO ?= go
GOLANGCI_LINT ?= golangci-lint
CROSSPLANE_CLI ?= crossplane
DOCKER ?= docker

GOLANGCILINT_VERSION ?= 2.15.0
CROSSPLANE_CLI_VERSION ?= v2.5.0

PLATFORM_OS ?= linux
PLATFORM_ARCH ?= arm64
# Canonical registry is ghcr.io; xpkg.upbound.io carries a crane-copied
# mirror (CI). Override REGISTRY to build against another one.
REGISTRY ?= ghcr.io/homeplaneio
IMAGE ?= $(REGISTRY)/$(PROJECT_NAME):$(VERSION)

OUTPUT_DIR ?= _output
BIN_DIR := cluster/images/$(PROJECT_NAME)/bin/$(PLATFORM_OS)_$(PLATFORM_ARCH)

.PHONY: all
all: build

# ====================================================================================
# Generate

.PHONY: generate
generate:
	$(GO) generate ./apis/...

# ====================================================================================
# Build / Test / Lint

.PHONY: build
build:
	$(GO) build ./...

.PHONY: test
test:
	$(GO) test ./...

.PHONY: lint
lint:
	$(GOLANGCI_LINT) run

.PHONY: reviewable
reviewable: generate lint test
	$(GO) mod tidy

# ====================================================================================
# Local development

# Run the provider out-of-cluster against the current kubeconfig context.
# CRDs must be installed first (make install-crds).
.PHONY: run
run:
	$(GO) run ./cmd/provider --debug

.PHONY: install-crds
install-crds: generate
	kubectl apply -f package/crds

# ====================================================================================
# Packaging

.PHONY: image
image:
	mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=$(PLATFORM_OS) GOARCH=$(PLATFORM_ARCH) $(GO) build -o $(BIN_DIR)/provider ./cmd/provider
	$(DOCKER) buildx build --platform=$(PLATFORM_OS)/$(PLATFORM_ARCH) --load -t $(IMAGE) \
		--build-arg TARGETOS=$(PLATFORM_OS) --build-arg TARGETARCH=$(PLATFORM_ARCH) \
		cluster/images/$(PROJECT_NAME)

.PHONY: xpkg.build
xpkg.build: generate
	mkdir -p $(OUTPUT_DIR)
	$(CROSSPLANE_CLI) xpkg build \
		--package-root=package \
		--embed-runtime-image=$(IMAGE) \
		--package-file=$(OUTPUT_DIR)/$(PROJECT_NAME)-$(VERSION).xpkg

.PHONY: xpkg.push
xpkg.push:
	$(CROSSPLANE_CLI) xpkg push --package-files=$(OUTPUT_DIR)/$(PROJECT_NAME)-$(VERSION).xpkg $(IMAGE)

.PHONY: clean
clean:
	rm -rf $(OUTPUT_DIR) cluster/images/$(PROJECT_NAME)/bin

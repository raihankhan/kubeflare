BINARY  := kubeflare
# Version is injected without the leading "v" so pkg/version.Version holds
# the bare semver (e.g. 0.0.1). Code that prints the version prepends "v".
# Resolution order:
#   1. $VERSION env var if set (e.g. `VERSION=0.2.0 make build`)
#   2. Fallback to 0.0.1 (current development release)
# Pass VERSION=git to opt-in to git-describe-based versioning.
ifeq ($(VERSION),git)
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null | sed 's/^release-v//; s/^v//')
endif
VERSION ?= 0.0.1
LDFLAGS := -ldflags "-s -w -X github.com/raihankhan/kubeflare/pkg/version.Version=$(VERSION)"

.PHONY: all build run clean test test-race lint tidy install docker snapshot help

all: build ## Build the binary

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Compile the binary
	go build $(LDFLAGS) -o $(BINARY) .

run: ## Run from source
	go run .

test: ## Run tests
	go test ./...

test-race: ## Run tests with race detector
	go test -race ./...

lint: ## Run linters
	golangci-lint run ./...

tidy: ## Tidy go modules
	go mod tidy

clean: ## Remove build artifacts
	rm -f $(BINARY)

install: ## Install to $GOBIN
	go install $(LDFLAGS) .

docker: ## Build a Docker image tagged kubeflare:dev
	docker build -t kubeflare:dev .

snapshot: ## Build release artifacts locally via goreleaser
	goreleaser release --snapshot --clean

.PHONY: version
version: ## Print the version that would be baked into the binary
	@echo $(VERSION)
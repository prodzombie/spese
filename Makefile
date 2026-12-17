export GOPRIVATE ?= github.com/prodzombie/shored
APP_NAME := spese
PKG := ./...
BIN := bin/$(APP_NAME)

.PHONY: all help setup tidy fmt vet lint test test-go test-frontend test-e2e frontend-install frontend-build build linux run run-demo run-e2e smoke-local clean dev nix-build nix-docker

all: help

help: ## Show this help message
	@echo "Spese - Net Worth + Expense Tracking"
	@echo ""
	@echo "Available commands:"
	@echo ""
	@echo "Nix:"
	@echo "  dev            Enter nix development shell"
	@echo "  nix-build      Build binary with nix (result/bin/spese)"
	@echo "  nix-docker     Build OCI image with nix"
	@echo ""
	@echo "Build:"
	@echo "  build          Build main application (bin/spese)"
	@echo "  linux          Build bin/spese-linux with the current embedded UI"
	@echo "  frontend-build Build the embedded React SPA"
	@echo "  clean          Remove build artifacts"
	@echo ""
	@echo "Run:"
	@echo "  run            Run application locally"
	@echo "  run-demo       Serve twelve months of example data"
	@echo ""
	@echo "Code quality:"
	@echo "  fmt            Format Go code"
	@echo "  vet            Run go vet"
	@echo "  lint           Run linter (golangci-lint)"
	@echo "  test           Run tests with race detector"
	@echo "  test-e2e       Run Playwright browser flows"
	@echo "  tidy           Run go mod tidy"

setup:
	@echo "Run 'nix develop' or 'make dev' to enter development shell"

dev:
	nix develop

# Give the isolated Nix builder local dependencies without passing credentials.
nix-docker: NIX_OUTPUT = \#docker
nix-build nix-docker:
	@set -e; \
	stage=$$(mktemp -d); \
	trap 'rm -rf "$$stage"' EXIT; \
	cp -R go.mod go.sum flake.nix flake.lock cmd internal web "$$stage/"; \
	GOWORK=off go mod vendor -o "$$stage/vendor"; \
	nix build "path:$$stage$(NIX_OUTPUT)"

tidy:
	go mod tidy

fmt:
	gofmt -s -w cmd internal web

vet:
	go vet $(PKG)

lint: vet
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run || echo "golangci-lint not installed; skipping"
	npm --prefix frontend run lint

test: test-go test-frontend

test-go:
	go test -race -cover $(PKG)

test-frontend:
	npm --prefix frontend run typecheck
	npm --prefix frontend test

test-e2e:
	npm --prefix frontend run test:e2e

frontend-install:
	npm --prefix frontend ci

frontend-build:
	npm --prefix frontend run build

build: frontend-build
	mkdir -p bin
	go build -ldflags='-s -w' -o $(BIN) ./cmd/spese

linux:
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux go build -trimpath -buildvcs=false -ldflags='-s -w' -o bin/spese-linux ./cmd/spese

run:
	go run ./cmd/spese

run-demo:
	SPESE_DEMO=true go run ./cmd/spese

run-e2e:
	SPESE_HOST=127.0.0.1 SPESE_PORT=8085 SPESE_DEMO=true go run ./cmd/spese

smoke-local:
	scripts/smoke.sh

clean:
	rm -rf bin result result-*

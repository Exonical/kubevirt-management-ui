.PHONY: dev build test lint clean help

# Variables
DOCKER_COMPOSE = docker compose
DOCKER = docker
IMAGE_REGISTRY ?= ghcr.io/exonical/kubevirt-management-ui
IMAGE_TAG ?= latest
GO = go
GOFLAGS ?= -v

# Colors
GREEN := \033[0;32m
NC := \033[0m

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "$(GREEN)%-20s$(NC) %s\n", $$1, $$2}'

# =============================================================================
# Development
# =============================================================================

dev: ## Start development environment
	$(DOCKER_COMPOSE) up --build

dev-backend: ## Start only backend in dev mode
	cd backend && $(GO) run ./cmd/server

dev-frontend: ## Start only frontend in dev mode
	cd frontend && npm run dev

logs: ## Show logs from all services
	$(DOCKER_COMPOSE) logs -f

stop: ## Stop development environment
	$(DOCKER_COMPOSE) down

restart: stop dev ## Restart development environment

# =============================================================================
# Build
# =============================================================================

build: build-backend build-frontend ## Build all artifacts

build-backend: ## Build backend binary
	cd backend && CGO_ENABLED=0 $(GO) build $(GOFLAGS) -o ../dist/server ./cmd/server

build-frontend: ## Build frontend static assets
	cd frontend && npm ci && npm run build

# =============================================================================
# Testing
# =============================================================================

test: backend-test frontend-test ## Run all tests

backend-test: ## Run backend tests
	cd backend && $(GO) test ./... -v -count=1

frontend-test: ## Run frontend tests
	cd frontend && npm test

# =============================================================================
# Linting
# =============================================================================

lint: lint-backend lint-frontend ## Run all linters

lint-backend: ## Lint backend code
	cd backend && golangci-lint run ./... 2>/dev/null || $(GO) vet ./...

lint-frontend: ## Lint frontend code
	cd frontend && npm run lint

# =============================================================================
# Docker
# =============================================================================

docker-build: docker-build-backend docker-build-frontend ## Build all Docker images

docker-build-backend: ## Build backend Docker image
	$(DOCKER) build -t $(IMAGE_REGISTRY)/backend:$(IMAGE_TAG) ./backend

docker-build-frontend: ## Build frontend Docker image
	$(DOCKER) build -t $(IMAGE_REGISTRY)/frontend:$(IMAGE_TAG) ./frontend

docker-push: ## Push all Docker images
	$(DOCKER) push $(IMAGE_REGISTRY)/backend:$(IMAGE_TAG)
	$(DOCKER) push $(IMAGE_REGISTRY)/frontend:$(IMAGE_TAG)

# =============================================================================
# Helm
# =============================================================================

helm-lint: ## Lint Helm chart
	helm lint helm/kubevirt-ui

helm-template: ## Template Helm chart
	helm template kubevirt-ui helm/kubevirt-ui

helm-package: ## Package Helm chart
	helm package helm/kubevirt-ui -d dist/

# =============================================================================
# Cleanup
# =============================================================================

clean: ## Clean all build artifacts
	rm -rf dist/
	rm -rf frontend/dist
	rm -rf frontend/node_modules
	$(DOCKER_COMPOSE) down -v --rmi local 2>/dev/null || true

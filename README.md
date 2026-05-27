# KubeVirt Management UI

A lightweight, Kubernetes-native web interface for managing virtual machines with KubeVirt.

## Overview

KubeVirt Management UI provides a simple, intuitive web interface for managing virtual machines in KubeVirt environments. It focuses on simplicity and minimal clicks while maintaining full power for advanced users.

### Key Features

- **VM Management** — Create, start, stop, restart, migrate VMs
- **Storage** — Manage DataVolumes, PVCs, snapshots
- **Network** — Configure VM networks (Kube-OVN support)
- **RBAC** — Kubernetes-native access control
- **YAML Editor** — Full control for power users
- **Consoles** — VNC and serial console access via WebSocket

### Design Principles

- **Kubernetes as Single Source of Truth** — No external databases
- **Stateless Backend** — All state lives in Kubernetes
- **Security by Default** — RBAC, minimal privileges
- **Air-gap Ready** — Works in isolated environments
- **GitOps Friendly** — Works with existing resources

## Architecture

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│    Frontend     │────▶│     Backend     │────▶│  Kubernetes API │
│  React + Vite   │     │   Go + Gin      │     │    KubeVirt     │
└─────────────────┘     └─────────────────┘     └─────────────────┘
```

- **Frontend**: React 18 + TypeScript + Vite + TailwindCSS
- **Backend**: Go 1.26.3 + Gin + client-go + gorilla/websocket
- **Data**: Kubernetes API (KubeVirt, CDI, Kube-OVN CRDs)

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for detailed architecture.

## Quick Start

### Prerequisites

- Go 1.26.3+
- Node.js 18+
- Docker (for containerized dev)
- kubectl configured with a KubeVirt cluster (optional for dev)

### Development

```bash
# Backend only (Go)
make dev-backend

# Frontend only
make dev-frontend

# Full stack (Docker Compose)
make dev

# Access:
#   UI       → http://localhost:3333
#   API      → http://localhost:8888
```

### Production Deployment

```bash
helm install kubevirt-ui ./helm/kubevirt-ui -n kubevirt-ui --create-namespace
```

See [docs/deployment.md](docs/deployment.md) for detailed deployment scenarios.

## Project Structure

```
kubevirt-management-ui/
├── backend/                    # Go backend (Gin + client-go)
│   ├── cmd/server/main.go     # Entry point
│   ├── internal/
│   │   ├── auth/              # OIDC/token/none auth providers
│   │   ├── config/            # Environment configuration
│   │   ├── http/              # HTTP router and handlers
│   │   │   ├── handlers/      # REST endpoint handlers
│   │   │   └── middleware/    # Auth, CORS middleware
│   │   ├── k8s/              # Kubernetes client wrapper
│   │   ├── models/           # Request/response types
│   │   ├── rbac/             # SubjectAccessReview helpers
│   │   ├── version/          # Build version info
│   │   └── ws/               # WebSocket handlers (VNC, serial, watch)
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
├── frontend/                   # React TypeScript frontend
│   ├── src/
│   │   ├── api/              # API client
│   │   ├── components/       # React components
│   │   ├── pages/            # Page components
│   │   └── hooks/            # Custom hooks
│   ├── Dockerfile
│   └── package.json
├── helm/                       # Helm chart
│   └── kubevirt-ui/
├── docs/                       # Documentation
├── docker-compose.yml          # Dev environment
├── Makefile                    # Build commands
└── README.md
```

## Available Commands

```bash
# Development
make dev              # Start full dev environment (Docker)
make dev-backend      # Start Go backend only
make dev-frontend     # Start frontend only
make stop             # Stop Docker containers

# Testing
make test             # Run all tests
make backend-test     # Run Go tests
make frontend-test    # Run frontend tests (vitest)

# Building
make build            # Build all artifacts
make build-backend    # Build Go binary
make build-frontend   # Build frontend static assets

# Docker
make docker-build     # Build Docker images
make docker-build-backend
make docker-build-frontend

# Linting
make lint             # Run all linters
make lint-backend     # Run Go vet / golangci-lint
make lint-frontend    # Run eslint

# Helm
make helm-lint        # Lint Helm chart
make helm-template    # Render Helm templates
make helm-package     # Package Helm chart

# Cleanup
make clean            # Remove build artifacts
```

## Authentication

Supports three modes (set via `AUTH_TYPE` env var):

| Mode | Description | Use Case |
|------|-------------|----------|
| `none` | No authentication | Local development only |
| `token` | Kubernetes bearer token | ServiceAccount-based access |
| `oidc` | OpenID Connect | Enterprise SSO integration |

See [docs/authentication.md](docs/authentication.md) for configuration details.

## WebSocket Console

VNC and serial console access uses WebSocket proxying:

- Browser → Backend WebSocket → KubeVirt subresource API
- Supports client certificates, bearer tokens, and SA token auth
- Token passed via `?token=` query parameter

See [docs/websocket-api.md](docs/websocket-api.md) for protocol details.

## Attribution

This project imports and adapts code from [mrybas/kubevirt-ui](https://github.com/mrybas/kubevirt-ui) (Apache-2.0 license). The Python/FastAPI backend has been replaced with a Go implementation while preserving the React/TypeScript frontend.

See [NOTICE](NOTICE) for full attribution.

## License

Apache-2.0 — see [LICENSE](LICENSE).

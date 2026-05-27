# Architecture

## Overview

KubeVirt Management UI follows a three-tier architecture:

```
┌─────────────────────────────────────────────────────────────────────┐
│                         Browser (Client)                             │
│  React 18 + TypeScript + Vite + TailwindCSS + React Query           │
└─────────────────────┬───────────────────────────────────────────────┘
                      │ HTTP REST + WebSocket
┌─────────────────────▼───────────────────────────────────────────────┐
│                         Backend (Go)                                  │
│  Gin HTTP Router + gorilla/websocket + client-go                     │
│  ┌─────────┐ ┌──────────┐ ┌─────────┐ ┌─────────┐ ┌────────────┐  │
│  │  Auth   │ │ Handlers │ │  RBAC   │ │   K8s   │ │ WebSocket  │  │
│  │Middleware│ │ (REST)   │ │SubjAccRv│ │ Client  │ │ Proxy      │  │
│  └─────────┘ └──────────┘ └─────────┘ └─────────┘ └────────────┘  │
└─────────────────────┬───────────────────────────────────────────────┘
                      │ Kubernetes API
┌─────────────────────▼───────────────────────────────────────────────┐
│                    Kubernetes Cluster                                 │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐              │
│  │ KubeVirt │ │   CDI    │ │ Kube-OVN │ │Core APIs │              │
│  │ VMs/VMIs │ │DataVolume│ │ Subnets  │ │NS/PVC/SA │              │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘              │
└─────────────────────────────────────────────────────────────────────┘
```

## Backend

The Go backend serves as a thin API gateway between the frontend and Kubernetes:

### Responsibilities

1. **Authentication** — Validates tokens (OIDC/K8s bearer/none)
2. **Authorization** — Uses SubjectAccessReview for RBAC checks
3. **API Translation** — Converts REST calls to Kubernetes API operations
4. **WebSocket Proxy** — Proxies VNC/serial console connections to KubeVirt
5. **Graceful Degradation** — Handles missing CRDs (CDI, Kube-OVN, snapshots)

### Key Design Decisions

- **No database** — All state in Kubernetes (ConfigMaps for profiles/templates)
- **No caching layer** — Queries K8s API directly (can add watch-based cache later)
- **Stateless** — Horizontally scalable, no session affinity needed
- **Dynamic client** — Uses unstructured client for CRDs without typed clients

### Directory Structure

```
backend/
├── cmd/server/main.go          # Entry point, config loading, server startup
├── internal/
│   ├── auth/                   # Token validation (OIDC, K8s, none)
│   ├── config/                 # Env var parsing with defaults
│   ├── http/
│   │   ├── router.go          # Route registration
│   │   ├── handlers/          # Handler implementations
│   │   └── middleware/        # Auth, CORS middleware
│   ├── k8s/                   # Kubernetes client initialization
│   ├── models/                # Shared types
│   ├── rbac/                  # SubjectAccessReview helpers
│   ├── version/               # Build metadata
│   └── ws/                    # WebSocket handlers
└── Dockerfile                  # Multi-stage build
```

## Frontend

The React frontend is a single-page application:

- **React 18** with hooks and functional components
- **React Router v7** for client-side routing
- **TanStack Query** for server state management
- **Zustand** for client state
- **TailwindCSS** for styling
- **Vite** for build tooling

## Authentication Flow

```
Browser                Backend               IdP (Dex/Keycloak)
  │                      │                        │
  │  GET /api/v1/auth/config                      │
  │─────────────────────▶│                        │
  │  {type:"oidc", ...}  │                        │
  │◀─────────────────────│                        │
  │                      │                        │
  │  Redirect to IdP     │                        │
  │──────────────────────────────────────────────▶│
  │  Auth code callback  │                        │
  │◀──────────────────────────────────────────────│
  │                      │                        │
  │  API call + Bearer token                      │
  │─────────────────────▶│                        │
  │                      │  Validate token (userinfo)
  │                      │───────────────────────▶│
  │  Response            │                        │
  │◀─────────────────────│                        │
```

## WebSocket Console Flow

```
Browser               Backend                KubeVirt API
  │                     │                       │
  │  WS /console/vnc?token=xxx                  │
  │────────────────────▶│                       │
  │                     │  Validate token       │
  │                     │  Connect to subresource API
  │                     │──────────────────────▶│
  │  Binary VNC frames  │  Binary VNC frames    │
  │◀───────────────────▶│◀─────────────────────▶│
  │                     │                       │
```

## Kubernetes Resources Used

| Resource | API Group | Purpose |
|----------|-----------|---------|
| VirtualMachine | kubevirt.io/v1 | VM lifecycle management |
| VirtualMachineInstance | kubevirt.io/v1 | Running VM status |
| VirtualMachineInstanceMigration | kubevirt.io/v1 | Live migration |
| DataVolume | cdi.kubevirt.io/v1beta1 | Disk image imports |
| PersistentVolumeClaim | v1 | Storage management |
| StorageClass | storage.k8s.io/v1 | Available storage backends |
| Namespace | v1 | Project isolation |
| ConfigMap | v1 | Profiles, templates, projects |
| SubjectAccessReview | authorization.k8s.io/v1 | RBAC checks |
| ProviderNetwork | kubeovn.io/v1 | Network infrastructure |
| Vlan | kubeovn.io/v1 | VLAN configuration |
| Subnet | kubeovn.io/v1 | Network segments |

# =============================================================================
# Stage 1: Build the Go binary
# =============================================================================
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X github.com/Exonical/kubevirt-management-ui/backend/internal/version.Version=$(cat VERSION 2>/dev/null || echo dev) \
    -X github.com/Exonical/kubevirt-management-ui/backend/internal/version.GitCommit=$(git rev-parse --short HEAD 2>/dev/null || echo unknown) \
    -X github.com/Exonical/kubevirt-management-ui/backend/internal/version.BuildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
    -o /app/server ./cmd/server

# =============================================================================
# Stage 2: Minimal runtime image
# =============================================================================
FROM alpine:3.20 AS runtime

RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -u 1000 appuser

WORKDIR /app

COPY --from=builder /app/server /app/server

# Security: run as non-root, read-only FS, drop capabilities
USER appuser

EXPOSE 8000

ENTRYPOINT ["/app/server"]

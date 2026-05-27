# Deployment Guide

## Prerequisites

- Kubernetes 1.28+
- KubeVirt installed on the cluster
- Helm 3.x (for Helm deployment)
- CDI (optional, for DataVolume support)
- Kube-OVN (optional, for advanced networking)

## Helm Deployment

### Basic Installation

```bash
helm install kubevirt-ui ./helm/kubevirt-ui \
  -n kubevirt-ui --create-namespace
```

### With OIDC Authentication

```bash
helm install kubevirt-ui ./helm/kubevirt-ui \
  -n kubevirt-ui --create-namespace \
  --set auth.type=oidc \
  --set auth.oidc.issuer=https://dex.example.com \
  --set auth.oidc.clientId=kubevirt-ui \
  --set auth.oidc.clientSecretRef.name=oidc-secret \
  --set auth.oidc.clientSecretRef.key=client-secret
```

### With Ingress

```bash
helm install kubevirt-ui ./helm/kubevirt-ui \
  -n kubevirt-ui --create-namespace \
  --set ingress.enabled=true \
  --set ingress.hosts[0].host=kubevirt.example.com \
  --set ingress.hosts[0].paths[0].path=/ \
  --set ingress.hosts[0].paths[0].pathType=Prefix
```

## Docker Compose (Development)

```bash
# Start all services
docker compose up --build

# Access:
#   UI:      http://localhost:3333
#   API:     http://localhost:8888
```

## Required RBAC Permissions

The backend ServiceAccount needs the following permissions:

```yaml
# Core Kubernetes
- apiGroups: [""]
  resources: [namespaces, pods, persistentvolumeclaims, configmaps, nodes]
  verbs: [get, list, watch, create, update, delete]

# Storage
- apiGroups: [storage.k8s.io]
  resources: [storageclasses]
  verbs: [get, list]

# KubeVirt
- apiGroups: [kubevirt.io]
  resources: [virtualmachines, virtualmachineinstances, virtualmachineinstancemigrations]
  verbs: [get, list, watch, create, update, patch, delete]

# KubeVirt subresources (VNC/console)
- apiGroups: [subresources.kubevirt.io]
  resources: [virtualmachineinstances/vnc, virtualmachineinstances/console]
  verbs: [get]

# CDI (optional)
- apiGroups: [cdi.kubevirt.io]
  resources: [datavolumes]
  verbs: [get, list, create, delete]

# Snapshots (optional)
- apiGroups: [snapshot.storage.k8s.io]
  resources: [volumesnapshots]
  verbs: [get, list, create, delete]

# Kube-OVN (optional)
- apiGroups: [kubeovn.io]
  resources: [provider-networks, vlans, subnets, ips]
  verbs: [get, list]

# RBAC checks
- apiGroups: [authorization.k8s.io]
  resources: [subjectaccessreviews]
  verbs: [create]
```

## Environment Variables

See [../.env.example](../.env.example) for all available configuration options.

## Troubleshooting

### Backend won't connect to Kubernetes

1. Check `KUBECONFIG` path or `K8S_IN_CLUSTER=true`
2. Verify ServiceAccount has required permissions
3. Check pod logs: `kubectl logs -l app.kubernetes.io/component=backend`

### VNC console fails

1. Verify KubeVirt is installed: `kubectl get kubevirt -A`
2. Check VMI is running: `kubectl get vmi -n <namespace>`
3. Verify subresources API access

### CDI features unavailable

CDI is optional. If not installed, DataVolume operations will return empty results gracefully.

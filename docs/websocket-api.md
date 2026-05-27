# WebSocket API Reference

## Overview

The backend provides WebSocket endpoints for real-time VM monitoring and console access. All WebSocket connections authenticate via the `?token=` query parameter since browsers cannot send custom headers on WebSocket upgrade requests.

## Endpoints

### VM Watch

```
WS /api/v1/watch/vms?token=<bearer_token>
```

Streams VM status changes in real-time.

**Messages (server → client):**
```json
{"type": "connected", "message": "VM watch active"}
{"type": "vm_event", "action": "MODIFIED", "object": {...}}
```

### VNC Console

```
WS /api/v1/namespaces/{namespace}/vms/{name}/console/vnc?token=<bearer_token>
```

Proxies binary VNC frames between the browser and KubeVirt's VNC subresource API.

**Flow:**
1. Browser upgrades to WebSocket
2. Backend validates token
3. Backend connects to KubeVirt: `GET /apis/subresources.kubevirt.io/v1/namespaces/{ns}/virtualmachineinstances/{name}/vnc`
4. Binary frames are proxied bidirectionally

**Close codes:**
- `1008` — Authentication failure
- `1011` — KubeVirt connection failed
- `1000` — Normal disconnect

### Serial Console

```
WS /api/v1/namespaces/{namespace}/vms/{name}/console/serial?token=<bearer_token>
```

Proxies terminal data between the browser and KubeVirt's console subresource API.

**Flow:**
1. Browser upgrades to WebSocket
2. Backend validates token
3. Backend connects to KubeVirt: `GET /apis/subresources.kubevirt.io/v1/namespaces/{ns}/virtualmachineinstances/{name}/console`
4. Text/binary frames proxied bidirectionally

## Authentication

When `AUTH_TYPE=none` (development only), no token is required. For `oidc` or `token` modes, the token must be passed as a query parameter.

## Backend-to-KubeVirt Authentication

The backend authenticates to the KubeVirt subresource API using one of:

1. **Client certificates** — From kubeconfig (e.g., Talos clusters)
2. **Bearer token** — From kubeconfig `api_key`
3. **ServiceAccount token** — From `/var/run/secrets/kubernetes.io/serviceaccount/token`

## Security Notes

- Tokens are never logged
- WebSocket connections respect namespace RBAC
- TLS is used for backend → KubeVirt connections when configured
- Close frames are sent on auth failure before connection termination

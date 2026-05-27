package models

// User represents an authenticated user.
type User struct {
	ID       string   `json:"id"`
	Email    string   `json:"email"`
	Username string   `json:"username"`
	Groups   []string `json:"groups"`
	Token    string   `json:"-"`
}

// AuthConfig is returned to the frontend so it knows how to authenticate.
type AuthConfig struct {
	Type                  string `json:"type"`
	Issuer                string `json:"issuer,omitempty"`
	ClientID              string `json:"clientId,omitempty"`
	AuthorizationEndpoint string `json:"authorizationEndpoint,omitempty"`
	TokenEndpoint         string `json:"tokenEndpoint,omitempty"`
	UserinfoEndpoint      string `json:"userinfoEndpoint,omitempty"`
	UserManagement        string `json:"userManagement"`
}

// HealthResponse is returned by /healthz and /readyz.
type HealthResponse struct {
	Status string `json:"status"`
}

// ErrorResponse represents an API error.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// VMListResponse wraps a list of VMs with total count.
type VMListResponse struct {
	Items []map[string]interface{} `json:"items"`
	Total int                      `json:"total"`
}

// NamespaceResponse wraps namespace info.
type NamespaceResponse struct {
	Name   string            `json:"name"`
	Labels map[string]string `json:"labels,omitempty"`
	Status string            `json:"status,omitempty"`
}

// StorageClassResponse wraps storage class info.
type StorageClassResponse struct {
	Name        string `json:"name"`
	Provisioner string `json:"provisioner"`
	IsDefault   bool   `json:"isDefault"`
}

// NodeResponse wraps cluster node info.
type NodeResponse struct {
	Name   string            `json:"name"`
	Labels map[string]string `json:"labels,omitempty"`
	Status string            `json:"status"`
	CPU    string            `json:"cpu"`
	Memory string            `json:"memory"`
}

// ClusterStatusResponse provides cluster-level status.
type ClusterStatusResponse struct {
	KubernetesVersion string `json:"kubernetesVersion"`
	KubeVirtVersion   string `json:"kubevirtVersion,omitempty"`
	NodeCount         int    `json:"nodeCount"`
	Ready             bool   `json:"ready"`
}

// ProjectResponse wraps project info stored in ConfigMaps.
type ProjectResponse struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"displayName,omitempty"`
	Namespaces  []string `json:"namespaces,omitempty"`
}

// ProfileResponse wraps user profile info stored in ConfigMaps.
type ProfileResponse struct {
	Username string   `json:"username"`
	Email    string   `json:"email,omitempty"`
	SSHKeys  []string `json:"sshKeys,omitempty"`
}

// TemplateResponse wraps VM template info stored in ConfigMaps.
type TemplateResponse struct {
	Name        string                 `json:"name"`
	DisplayName string                 `json:"displayName,omitempty"`
	Description string                 `json:"description,omitempty"`
	Spec        map[string]interface{} `json:"spec,omitempty"`
}

// DataVolumeRequest represents a request to create a DataVolume.
type DataVolumeRequest struct {
	Name         string `json:"name" binding:"required"`
	Namespace    string `json:"namespace" binding:"required"`
	Size         string `json:"size" binding:"required"`
	StorageClass string `json:"storageClass,omitempty"`
	Source       DVSource `json:"source" binding:"required"`
}

// DVSource describes the source for a DataVolume.
type DVSource struct {
	Type     string `json:"type" binding:"required"` // http, registry, pvc, s3
	URL      string `json:"url,omitempty"`
	Registry string `json:"registry,omitempty"`
	PVCName  string `json:"pvcName,omitempty"`
	PVCNamespace string `json:"pvcNamespace,omitempty"`
}

// VMCreateRequest represents a request to create a VM.
type VMCreateRequest struct {
	Name        string                 `json:"name" binding:"required"`
	DisplayName string                 `json:"displayName,omitempty"`
	Namespace   string                 `json:"namespace" binding:"required"`
	Template    string                 `json:"template,omitempty"`
	Spec        map[string]interface{} `json:"spec,omitempty"`
	Start       bool                   `json:"start"`
}

// FeaturesResponse returns enabled feature flags.
type FeaturesResponse struct {
	EnableTenants bool `json:"enableTenants"`
}

package config

import (
	"os"
	"strings"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	// Server
	Port     string
	LogLevel string

	// CORS
	CORSOrigins []string

	// Kubernetes
	Kubeconfig   string
	K8sInCluster bool

	// Auth
	AuthType         string // "none", "token", "oidc"
	OIDCIssuer       string
	OIDCInternalURL  string
	OIDCClientID     string
	OIDCClientSecret string
	AdminGroups      []string

	// Features
	EnableTenants bool

	// Metrics
	MetricsDirect  string
	MetricsService string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	c := &Config{
		Port:             envOrDefault("PORT", "8000"),
		LogLevel:         envOrDefault("LOG_LEVEL", "INFO"),
		CORSOrigins:      splitCSV(envOrDefault("CORS_ORIGINS", "")),
		Kubeconfig:       envOrDefault("KUBECONFIG", ""),
		K8sInCluster:     envOrDefault("K8S_IN_CLUSTER", "false") == "true",
		AuthType:         envOrDefault("AUTH_TYPE", "none"),
		OIDCIssuer:       envOrDefault("OIDC_ISSUER", ""),
		OIDCInternalURL:  envOrDefault("OIDC_INTERNAL_URL", ""),
		OIDCClientID:     envOrDefault("OIDC_CLIENT_ID", "kubevirt-ui"),
		OIDCClientSecret: envOrDefault("OIDC_CLIENT_SECRET", ""),
		AdminGroups:      splitCSV(envOrDefault("ADMIN_GROUPS", "kubevirt-ui-admins")),
		EnableTenants:    envOrDefault("ENABLE_TENANTS", "false") == "true",
		MetricsDirect:    envOrDefault("METRICS_DIRECT", ""),
		MetricsService:   envOrDefault("METRICS_SERVICE", ""),
	}
	return c
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

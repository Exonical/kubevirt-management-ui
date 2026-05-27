package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	// Clear any env vars that might interfere
	os.Unsetenv("PORT")
	os.Unsetenv("LOG_LEVEL")
	os.Unsetenv("AUTH_TYPE")
	os.Unsetenv("CORS_ORIGINS")
	os.Unsetenv("K8S_IN_CLUSTER")
	os.Unsetenv("ENABLE_TENANTS")

	cfg := Load()

	if cfg.Port != "8000" {
		t.Errorf("expected Port=8000, got %s", cfg.Port)
	}
	if cfg.LogLevel != "INFO" {
		t.Errorf("expected LogLevel=INFO, got %s", cfg.LogLevel)
	}
	if cfg.AuthType != "none" {
		t.Errorf("expected AuthType=none, got %s", cfg.AuthType)
	}
	if cfg.K8sInCluster {
		t.Error("expected K8sInCluster=false")
	}
	if cfg.EnableTenants {
		t.Error("expected EnableTenants=false")
	}
	if len(cfg.CORSOrigins) != 0 {
		t.Errorf("expected empty CORSOrigins, got %v", cfg.CORSOrigins)
	}
}

func TestLoadFromEnv(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("AUTH_TYPE", "oidc")
	os.Setenv("CORS_ORIGINS", "http://localhost:3000, http://example.com")
	os.Setenv("K8S_IN_CLUSTER", "true")
	os.Setenv("ADMIN_GROUPS", "admins,platform-team")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("AUTH_TYPE")
		os.Unsetenv("CORS_ORIGINS")
		os.Unsetenv("K8S_IN_CLUSTER")
		os.Unsetenv("ADMIN_GROUPS")
	}()

	cfg := Load()

	if cfg.Port != "9090" {
		t.Errorf("expected Port=9090, got %s", cfg.Port)
	}
	if cfg.AuthType != "oidc" {
		t.Errorf("expected AuthType=oidc, got %s", cfg.AuthType)
	}
	if !cfg.K8sInCluster {
		t.Error("expected K8sInCluster=true")
	}
	if len(cfg.CORSOrigins) != 2 {
		t.Fatalf("expected 2 CORS origins, got %d", len(cfg.CORSOrigins))
	}
	if cfg.CORSOrigins[0] != "http://localhost:3000" {
		t.Errorf("expected first origin http://localhost:3000, got %s", cfg.CORSOrigins[0])
	}
	if len(cfg.AdminGroups) != 2 || cfg.AdminGroups[0] != "admins" {
		t.Errorf("unexpected AdminGroups: %v", cfg.AdminGroups)
	}
}

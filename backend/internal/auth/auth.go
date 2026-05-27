package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/config"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/models"
)

// OIDCDiscovery holds cached OIDC discovery document fields.
type OIDCDiscovery struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	UserinfoEndpoint      string `json:"userinfo_endpoint"`
	JWKSURI               string `json:"jwks_uri"`
}

// Provider handles authentication for the application.
type Provider struct {
	cfg       *config.Config
	discovery *OIDCDiscovery
	mu        sync.RWMutex
	fetchedAt time.Time
}

// NewProvider creates a new auth provider.
func NewProvider(cfg *config.Config) *Provider {
	return &Provider{cfg: cfg}
}

// GetAuthConfig returns the auth configuration for the frontend.
func (p *Provider) GetAuthConfig() (*models.AuthConfig, error) {
	switch p.cfg.AuthType {
	case "none":
		return &models.AuthConfig{
			Type:           "none",
			UserManagement: "none",
		}, nil
	case "token":
		return &models.AuthConfig{
			Type:           "token",
			UserManagement: "none",
		}, nil
	case "oidc":
		disc, err := p.getDiscovery()
		if err != nil {
			return &models.AuthConfig{
				Type:           "oidc",
				Issuer:         p.cfg.OIDCIssuer,
				ClientID:       p.cfg.OIDCClientID,
				UserManagement: "external",
			}, nil
		}
		return &models.AuthConfig{
			Type:                  "oidc",
			Issuer:                p.cfg.OIDCIssuer,
			ClientID:              p.cfg.OIDCClientID,
			AuthorizationEndpoint: disc.AuthorizationEndpoint,
			TokenEndpoint:         disc.TokenEndpoint,
			UserinfoEndpoint:      disc.UserinfoEndpoint,
			UserManagement:        "external",
		}, nil
	default:
		return &models.AuthConfig{Type: "none", UserManagement: "none"}, nil
	}
}

// ValidateToken validates a bearer token and returns the user.
func (p *Provider) ValidateToken(ctx context.Context, token string) (*models.User, error) {
	switch p.cfg.AuthType {
	case "none":
		return &models.User{
			ID:       "dev-user",
			Email:    "dev@localhost",
			Username: "dev",
			Groups:   p.cfg.AdminGroups,
			Token:    "",
		}, nil
	case "token":
		return p.validateK8sToken(ctx, token)
	case "oidc":
		return p.validateOIDCToken(ctx, token)
	default:
		return nil, fmt.Errorf("unknown auth type: %s", p.cfg.AuthType)
	}
}

// validateK8sToken validates a Kubernetes bearer token using TokenReview.
func (p *Provider) validateK8sToken(ctx context.Context, token string) (*models.User, error) {
	// Token validation is delegated to the K8s API via TokenReview.
	// This is handled at the middleware level using client-go.
	// Here we return a placeholder — the actual validation happens in middleware.
	return &models.User{
		ID:       "k8s-user",
		Username: "k8s-user",
		Token:    token,
	}, nil
}

// validateOIDCToken validates an OIDC token by calling the userinfo endpoint.
func (p *Provider) validateOIDCToken(ctx context.Context, token string) (*models.User, error) {
	disc, err := p.getDiscovery()
	if err != nil {
		return nil, fmt.Errorf("failed to get OIDC discovery: %w", err)
	}

	if disc.UserinfoEndpoint == "" {
		return nil, fmt.Errorf("OIDC userinfo endpoint not available")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, disc.UserinfoEndpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("userinfo request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("userinfo returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var userinfo struct {
		Sub    string   `json:"sub"`
		Email  string   `json:"email"`
		Name   string   `json:"name"`
		Groups []string `json:"groups"`
	}
	if err := json.Unmarshal(body, &userinfo); err != nil {
		return nil, fmt.Errorf("failed to parse userinfo: %w", err)
	}

	username := userinfo.Name
	if username == "" {
		username = userinfo.Email
	}

	return &models.User{
		ID:       userinfo.Sub,
		Email:    userinfo.Email,
		Username: username,
		Groups:   userinfo.Groups,
		Token:    token,
	}, nil
}

// getDiscovery fetches and caches the OIDC discovery document.
func (p *Provider) getDiscovery() (*OIDCDiscovery, error) {
	p.mu.RLock()
	if p.discovery != nil && time.Since(p.fetchedAt) < time.Hour {
		defer p.mu.RUnlock()
		return p.discovery, nil
	}
	p.mu.RUnlock()

	p.mu.Lock()
	defer p.mu.Unlock()

	// Double-check after acquiring write lock
	if p.discovery != nil && time.Since(p.fetchedAt) < time.Hour {
		return p.discovery, nil
	}

	baseURL := p.cfg.OIDCInternalURL
	if baseURL == "" {
		baseURL = p.cfg.OIDCIssuer
	}
	if baseURL == "" {
		return nil, fmt.Errorf("OIDC issuer not configured")
	}

	discoveryURL := strings.TrimRight(baseURL, "/") + "/.well-known/openid-configuration"
	slog.Info("Fetching OIDC discovery", "url", discoveryURL)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, discoveryURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OIDC discovery request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OIDC discovery returned status %d", resp.StatusCode)
	}

	var disc OIDCDiscovery
	if err := json.NewDecoder(resp.Body).Decode(&disc); err != nil {
		return nil, fmt.Errorf("failed to parse OIDC discovery: %w", err)
	}

	p.discovery = &disc
	p.fetchedAt = time.Now()
	return p.discovery, nil
}

// IsAdmin checks if the user belongs to any admin group.
func (p *Provider) IsAdmin(user *models.User) bool {
	for _, ug := range user.Groups {
		for _, ag := range p.cfg.AdminGroups {
			if ug == ag {
				return true
			}
		}
	}
	return false
}

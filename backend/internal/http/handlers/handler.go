package handlers

import (
	"github.com/Exonical/kubevirt-management-ui/backend/internal/auth"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/config"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/k8s"
)

// Handler holds shared dependencies for all HTTP handlers.
type Handler struct {
	cfg          *config.Config
	k8sClient    *k8s.Client
	authProvider *auth.Provider
}

// NewHandler creates a new Handler with the given dependencies.
func NewHandler(cfg *config.Config, k8sClient *k8s.Client, authProvider *auth.Provider) *Handler {
	return &Handler{
		cfg:          cfg,
		k8sClient:    k8sClient,
		authProvider: authProvider,
	}
}

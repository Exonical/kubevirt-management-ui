package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/models"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/version"
)

// GetConfig returns the application configuration for the frontend.
func (h *Handler) GetConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"version":       version.Version,
		"authType":      h.cfg.AuthType,
		"enableTenants": h.cfg.EnableTenants,
	})
}

// GetAuthConfig returns the auth configuration for the frontend.
func (h *Handler) GetAuthConfig(c *gin.Context) {
	authCfg, err := h.authProvider.GetAuthConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "internal_error", Message: "Failed to get auth config",
		})
		return
	}
	c.JSON(http.StatusOK, authCfg)
}

// GetFeatures returns enabled feature flags.
func (h *Handler) GetFeatures(c *gin.Context) {
	c.JSON(http.StatusOK, models.FeaturesResponse{
		EnableTenants: h.cfg.EnableTenants,
	})
}

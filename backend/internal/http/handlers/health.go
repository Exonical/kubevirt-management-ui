package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/models"
)

// Healthz returns a simple health check response.
func (h *Handler) Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, models.HealthResponse{Status: "ok"})
}

// Readyz checks if the backend is ready to serve traffic.
func (h *Handler) Readyz(c *gin.Context) {
	if h.k8sClient == nil {
		c.JSON(http.StatusServiceUnavailable, models.HealthResponse{Status: "not ready"})
		return
	}
	c.JSON(http.StatusOK, models.HealthResponse{Status: "ok"})
}

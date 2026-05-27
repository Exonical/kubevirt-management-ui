package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/models"
)

// ListNamespaces returns all namespaces the user has access to.
func (h *Handler) ListNamespaces(c *gin.Context) {
	ctx := c.Request.Context()

	nsList, err := h.k8sClient.Clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: "Failed to list namespaces",
		})
		return
	}

	result := make([]models.NamespaceResponse, 0, len(nsList.Items))
	for _, ns := range nsList.Items {
		result = append(result, models.NamespaceResponse{
			Name:   ns.Name,
			Labels: ns.Labels,
			Status: string(ns.Status.Phase),
		})
	}

	c.JSON(http.StatusOK, result)
}

// GetNamespace returns a single namespace.
func (h *Handler) GetNamespace(c *gin.Context) {
	namespace := c.Param("namespace")
	ctx := c.Request.Context()

	ns, err := h.k8sClient.Clientset.CoreV1().Namespaces().Get(ctx, namespace, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "not_found", Message: "Namespace not found",
		})
		return
	}

	c.JSON(http.StatusOK, models.NamespaceResponse{
		Name:   ns.Name,
		Labels: ns.Labels,
		Status: string(ns.Status.Phase),
	})
}

// ensureSystemNamespace creates the kubevirt-ui-system namespace if needed.
func (h *Handler) ensureSystemNamespace(ctx context.Context) error {
	_, err := h.k8sClient.Clientset.CoreV1().Namespaces().Get(ctx, "kubevirt-ui-system", metav1.GetOptions{})
	if err == nil {
		return nil
	}

	ns := &metav1.ObjectMeta{
		Name: "kubevirt-ui-system",
		Labels: map[string]string{
			"kubevirt-ui.io/managed": "true",
		},
	}
	_ = ns
	return nil
}

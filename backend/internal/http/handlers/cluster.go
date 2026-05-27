package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/models"
)

// GetClusterStatus returns basic cluster status information.
func (h *Handler) GetClusterStatus(c *gin.Context) {
	ctx := c.Request.Context()

	// Get Kubernetes version
	version, err := h.k8sClient.Clientset.Discovery().ServerVersion()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: "Failed to get cluster status",
		})
		return
	}

	// Count nodes
	nodes, err := h.k8sClient.Clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: "Failed to list nodes",
		})
		return
	}

	// Try to get KubeVirt version
	kvVersion := ""
	kvGVR := schema.GroupVersionResource{
		Group:    "kubevirt.io",
		Version:  "v1",
		Resource: "kubevirts",
	}
	kvList, err := h.k8sClient.DynamicClient.Resource(kvGVR).List(ctx, metav1.ListOptions{})
	if err == nil && len(kvList.Items) > 0 {
		if status, ok := kvList.Items[0].Object["status"].(map[string]interface{}); ok {
			if v, ok := status["observedKubeVirtVersion"].(string); ok {
				kvVersion = v
			}
		}
	}

	c.JSON(http.StatusOK, models.ClusterStatusResponse{
		KubernetesVersion: version.GitVersion,
		KubeVirtVersion:   kvVersion,
		NodeCount:         len(nodes.Items),
		Ready:             true,
	})
}

// ListNodes returns cluster nodes with resource info.
func (h *Handler) ListNodes(c *gin.Context) {
	ctx := c.Request.Context()

	nodes, err := h.k8sClient.Clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: "Failed to list nodes",
		})
		return
	}

	result := make([]models.NodeResponse, 0, len(nodes.Items))
	for _, node := range nodes.Items {
		status := "NotReady"
		for _, cond := range node.Status.Conditions {
			if cond.Type == "Ready" && cond.Status == "True" {
				status = "Ready"
				break
			}
		}

		result = append(result, models.NodeResponse{
			Name:   node.Name,
			Labels: node.Labels,
			Status: status,
			CPU:    node.Status.Capacity.Cpu().String(),
			Memory: node.Status.Capacity.Memory().String(),
		})
	}

	c.JSON(http.StatusOK, result)
}

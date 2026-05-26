package handlers

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var (
	providerNetworkGVR = schema.GroupVersionResource{
		Group:    "kubeovn.io",
		Version:  "v1",
		Resource: "provider-networks",
	}
	vlanGVR = schema.GroupVersionResource{
		Group:    "kubeovn.io",
		Version:  "v1",
		Resource: "vlans",
	}
	subnetGVR = schema.GroupVersionResource{
		Group:    "kubeovn.io",
		Version:  "v1",
		Resource: "subnets",
	}
)

// ListProviderNetworks lists Kube-OVN ProviderNetworks.
func (h *Handler) ListProviderNetworks(c *gin.Context) {
	ctx := c.Request.Context()

	result, err := h.k8sClient.DynamicClient.Resource(providerNetworkGVR).List(ctx, metav1.ListOptions{})
	if err != nil {
		slog.Debug("Kube-OVN ProviderNetworks not available", "error", err)
		c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "available": false})
		return
	}

	items := unstructuredToMaps(result.Items)
	c.JSON(http.StatusOK, gin.H{"items": items, "available": true})
}

// ListVlans lists Kube-OVN VLANs.
func (h *Handler) ListVlans(c *gin.Context) {
	ctx := c.Request.Context()

	result, err := h.k8sClient.DynamicClient.Resource(vlanGVR).List(ctx, metav1.ListOptions{})
	if err != nil {
		slog.Debug("Kube-OVN VLANs not available", "error", err)
		c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "available": false})
		return
	}

	items := unstructuredToMaps(result.Items)
	c.JSON(http.StatusOK, gin.H{"items": items, "available": true})
}

// ListSubnets lists Kube-OVN Subnets.
func (h *Handler) ListSubnets(c *gin.Context) {
	ctx := c.Request.Context()

	result, err := h.k8sClient.DynamicClient.Resource(subnetGVR).List(ctx, metav1.ListOptions{})
	if err != nil {
		slog.Debug("Kube-OVN Subnets not available", "error", err)
		c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "available": false})
		return
	}

	items := unstructuredToMaps(result.Items)
	c.JSON(http.StatusOK, gin.H{"items": items, "available": true})
}

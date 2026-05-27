package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/models"
)

var (
	dataVolumeGVR = schema.GroupVersionResource{
		Group:    "cdi.kubevirt.io",
		Version:  "v1beta1",
		Resource: "datavolumes",
	}
)

// ListDataVolumes lists CDI DataVolumes in a namespace.
func (h *Handler) ListDataVolumes(c *gin.Context) {
	namespace := c.Param("namespace")
	ctx := c.Request.Context()

	result, err := h.k8sClient.DynamicClient.Resource(dataVolumeGVR).Namespace(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		slog.Warn("Failed to list DataVolumes (CDI may not be installed)", "error", err)
		c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
		return
	}

	items := unstructuredToMaps(result.Items)
	c.JSON(http.StatusOK, gin.H{"items": items, "total": len(items)})
}

// CreateDataVolume creates a CDI DataVolume.
func (h *Handler) CreateDataVolume(c *gin.Context) {
	namespace := c.Param("namespace")
	ctx := c.Request.Context()

	var req models.DataVolumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "validation_error", Message: err.Error(),
		})
		return
	}

	dv := buildDataVolumeObject(req, namespace)
	result, err := h.k8sClient.DynamicClient.Resource(dataVolumeGVR).Namespace(namespace).Create(ctx, dv, metav1.CreateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: fmt.Sprintf("Failed to create DataVolume: %v", err),
		})
		return
	}

	c.JSON(http.StatusCreated, result.Object)
}

// ListPVCs lists PersistentVolumeClaims in a namespace.
func (h *Handler) ListPVCs(c *gin.Context) {
	namespace := c.Param("namespace")
	ctx := c.Request.Context()

	pvcs, err := h.k8sClient.Clientset.CoreV1().PersistentVolumeClaims(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: "Failed to list PVCs",
		})
		return
	}

	items := make([]map[string]interface{}, 0, len(pvcs.Items))
	for _, pvc := range pvcs.Items {
		items = append(items, map[string]interface{}{
			"name":         pvc.Name,
			"namespace":    pvc.Namespace,
			"status":       string(pvc.Status.Phase),
			"capacity":     pvc.Status.Capacity.Storage().String(),
			"storageClass": safeDeref(pvc.Spec.StorageClassName),
			"accessModes":  pvc.Spec.AccessModes,
		})
	}

	c.JSON(http.StatusOK, gin.H{"items": items, "total": len(items)})
}

// ListStorageClasses lists all StorageClasses.
func (h *Handler) ListStorageClasses(c *gin.Context) {
	ctx := c.Request.Context()

	scs, err := h.k8sClient.Clientset.StorageV1().StorageClasses().List(ctx, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: "Failed to list storage classes",
		})
		return
	}

	result := make([]models.StorageClassResponse, 0, len(scs.Items))
	for _, sc := range scs.Items {
		isDefault := sc.Annotations["storageclass.kubernetes.io/is-default-class"] == "true"
		result = append(result, models.StorageClassResponse{
			Name:        sc.Name,
			Provisioner: sc.Provisioner,
			IsDefault:   isDefault,
		})
	}

	c.JSON(http.StatusOK, result)
}

// ListSnapshots lists VolumeSnapshots in a namespace (graceful degradation if CRD absent).
func (h *Handler) ListSnapshots(c *gin.Context) {
	namespace := c.Param("namespace")
	ctx := c.Request.Context()

	snapshotGVR := schema.GroupVersionResource{
		Group:    "snapshot.storage.k8s.io",
		Version:  "v1",
		Resource: "volumesnapshots",
	}

	result, err := h.k8sClient.DynamicClient.Resource(snapshotGVR).Namespace(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		// Graceful degradation: snapshots CRD may not be installed
		c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0, "available": false})
		return
	}

	items := unstructuredToMaps(result.Items)
	c.JSON(http.StatusOK, gin.H{"items": items, "total": len(items), "available": true})
}

func buildDataVolumeObject(req models.DataVolumeRequest, namespace string) *unstructured.Unstructured {
	source := map[string]interface{}{}
	switch req.Source.Type {
	case "http":
		source["http"] = map[string]interface{}{"url": req.Source.URL}
	case "registry":
		source["registry"] = map[string]interface{}{"url": req.Source.Registry}
	case "pvc":
		source["pvc"] = map[string]interface{}{
			"name":      req.Source.PVCName,
			"namespace": req.Source.PVCNamespace,
		}
	case "s3":
		source["s3"] = map[string]interface{}{"url": req.Source.URL}
	}

	dv := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "cdi.kubevirt.io/v1beta1",
			"kind":       "DataVolume",
			"metadata": map[string]interface{}{
				"name":      req.Name,
				"namespace": namespace,
			},
			"spec": map[string]interface{}{
				"source": source,
				"pvc": map[string]interface{}{
					"accessModes": []interface{}{"ReadWriteOnce"},
					"resources": map[string]interface{}{
						"requests": map[string]interface{}{
							"storage": req.Size,
						},
					},
				},
			},
		},
	}

	if req.StorageClass != "" {
		pvc := dv.Object["spec"].(map[string]interface{})["pvc"].(map[string]interface{})
		pvc["storageClassName"] = req.StorageClass
	}

	return dv
}

func buildDataVolumeObjectForTest(req models.DataVolumeRequest) *unstructured.Unstructured {
	return buildDataVolumeObject(req, req.Namespace)
}

func safeDeref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func listVolumeSnapshotsInNamespace(ctx context.Context, h *Handler, namespace string) ([]map[string]interface{}, error) {
	snapshotGVR := schema.GroupVersionResource{
		Group:    "snapshot.storage.k8s.io",
		Version:  "v1",
		Resource: "volumesnapshots",
	}
	result, err := h.k8sClient.DynamicClient.Resource(snapshotGVR).Namespace(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	return unstructuredToMaps(result.Items), nil
}

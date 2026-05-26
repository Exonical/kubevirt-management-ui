package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/models"
)

var (
	vmGVR = schema.GroupVersionResource{
		Group:    "kubevirt.io",
		Version:  "v1",
		Resource: "virtualmachines",
	}
	vmiGVR = schema.GroupVersionResource{
		Group:    "kubevirt.io",
		Version:  "v1",
		Resource: "virtualmachineinstances",
	}
	vmMigrationGVR = schema.GroupVersionResource{
		Group:    "kubevirt.io",
		Version:  "v1",
		Resource: "virtualmachineinstancemigrations",
	}
)

// ListVMs lists VirtualMachines in a namespace.
func (h *Handler) ListVMs(c *gin.Context) {
	namespace := c.Param("namespace")
	ctx := c.Request.Context()

	var items []map[string]interface{}
	var err error

	if namespace != "" {
		items, err = h.listVMsInNamespace(ctx, namespace)
	} else {
		items, err = h.listAllVMs(ctx)
	}
	if err != nil {
		slog.Error("Failed to list VMs", "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: "Failed to list virtual machines",
		})
		return
	}

	c.JSON(http.StatusOK, models.VMListResponse{
		Items: items,
		Total: len(items),
	})
}

func (h *Handler) listVMsInNamespace(ctx context.Context, namespace string) ([]map[string]interface{}, error) {
	result, err := h.k8sClient.DynamicClient.Resource(vmGVR).Namespace(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	return unstructuredToMaps(result.Items), nil
}

func (h *Handler) listAllVMs(ctx context.Context) ([]map[string]interface{}, error) {
	result, err := h.k8sClient.DynamicClient.Resource(vmGVR).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	return unstructuredToMaps(result.Items), nil
}

// GetVM gets a specific VirtualMachine.
func (h *Handler) GetVM(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")
	ctx := c.Request.Context()

	vm, err := h.k8sClient.DynamicClient.Resource(vmGVR).Namespace(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "not_found", Message: fmt.Sprintf("VM %s/%s not found", namespace, name),
		})
		return
	}

	c.JSON(http.StatusOK, vm.Object)
}

// CreateVM creates a new VirtualMachine.
func (h *Handler) CreateVM(c *gin.Context) {
	namespace := c.Param("namespace")
	ctx := c.Request.Context()

	var req models.VMCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "validation_error", Message: err.Error(),
		})
		return
	}

	if req.Namespace == "" {
		req.Namespace = namespace
	}

	vmObj := buildVMObject(req)
	result, err := h.k8sClient.DynamicClient.Resource(vmGVR).Namespace(req.Namespace).Create(ctx, vmObj, metav1.CreateOptions{})
	if err != nil {
		slog.Error("Failed to create VM", "error", err, "name", req.Name, "namespace", req.Namespace)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: fmt.Sprintf("Failed to create VM: %v", err),
		})
		return
	}

	c.JSON(http.StatusCreated, result.Object)
}

// UpdateVM updates an existing VirtualMachine.
func (h *Handler) UpdateVM(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")
	ctx := c.Request.Context()

	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "validation_error", Message: err.Error(),
		})
		return
	}

	obj := &unstructured.Unstructured{Object: body}
	obj.SetName(name)
	obj.SetNamespace(namespace)

	result, err := h.k8sClient.DynamicClient.Resource(vmGVR).Namespace(namespace).Update(ctx, obj, metav1.UpdateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: fmt.Sprintf("Failed to update VM: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, result.Object)
}

// DeleteVM deletes a VirtualMachine.
func (h *Handler) DeleteVM(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")
	ctx := c.Request.Context()

	err := h.k8sClient.DynamicClient.Resource(vmGVR).Namespace(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: fmt.Sprintf("Failed to delete VM: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("VM %s/%s deleted", namespace, name)})
}

// StartVM patches the VM runStrategy to Always.
func (h *Handler) StartVM(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")
	ctx := c.Request.Context()

	patch := []byte(`{"spec":{"runStrategy":"Always"}}`)
	_, err := h.k8sClient.DynamicClient.Resource(vmGVR).Namespace(namespace).Patch(ctx, name, types.MergePatchType, patch, metav1.PatchOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: fmt.Sprintf("Failed to start VM: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("VM %s/%s started", namespace, name)})
}

// StopVM patches the VM runStrategy to Halted.
func (h *Handler) StopVM(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")
	ctx := c.Request.Context()

	patch := []byte(`{"spec":{"runStrategy":"Halted"}}`)
	_, err := h.k8sClient.DynamicClient.Resource(vmGVR).Namespace(namespace).Patch(ctx, name, types.MergePatchType, patch, metav1.PatchOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: fmt.Sprintf("Failed to stop VM: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("VM %s/%s stopped", namespace, name)})
}

// RestartVM deletes the VMI to trigger a recreate.
func (h *Handler) RestartVM(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")
	ctx := c.Request.Context()

	err := h.k8sClient.DynamicClient.Resource(vmiGVR).Namespace(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: fmt.Sprintf("Failed to restart VM: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("VM %s/%s restarting", namespace, name)})
}

// MigrateVM creates a VirtualMachineInstanceMigration.
func (h *Handler) MigrateVM(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")
	ctx := c.Request.Context()

	migration := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "kubevirt.io/v1",
			"kind":       "VirtualMachineInstanceMigration",
			"metadata": map[string]interface{}{
				"namespace":    namespace,
				"generateName": name + "-migration-",
			},
			"spec": map[string]interface{}{
				"vmiName": name,
			},
		},
	}

	_, err := h.k8sClient.DynamicClient.Resource(vmMigrationGVR).Namespace(namespace).Create(ctx, migration, metav1.CreateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: fmt.Sprintf("Failed to migrate VM: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("VM %s/%s migration initiated", namespace, name)})
}

// GetVMI gets a VirtualMachineInstance.
func (h *Handler) GetVMI(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")
	ctx := c.Request.Context()

	vmi, err := h.k8sClient.DynamicClient.Resource(vmiGVR).Namespace(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "not_found", Message: fmt.Sprintf("VMI %s/%s not found", namespace, name),
		})
		return
	}

	c.JSON(http.StatusOK, vmi.Object)
}

// buildVMObject constructs an unstructured VM object from the create request.
func buildVMObject(req models.VMCreateRequest) *unstructured.Unstructured {
	vm := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "kubevirt.io/v1",
			"kind":       "VirtualMachine",
			"metadata": map[string]interface{}{
				"name":      req.Name,
				"namespace": req.Namespace,
			},
		},
	}

	if req.Spec != nil {
		vm.Object["spec"] = req.Spec
	} else {
		runStrategy := "Halted"
		if req.Start {
			runStrategy = "Always"
		}
		vm.Object["spec"] = map[string]interface{}{
			"runStrategy": runStrategy,
			"template": map[string]interface{}{
				"spec": map[string]interface{}{
					"domain": map[string]interface{}{
						"resources": map[string]interface{}{
							"requests": map[string]interface{}{
								"memory": "1Gi",
							},
						},
					},
				},
			},
		}
	}

	if req.DisplayName != "" {
		annotations := map[string]interface{}{
			"kubevirt-ui.io/display-name": req.DisplayName,
		}
		metadata := vm.Object["metadata"].(map[string]interface{})
		metadata["annotations"] = annotations
	}

	return vm
}

// VMStartPatch returns the JSON patch for starting a VM.
func VMStartPatch() []byte {
	return []byte(`{"spec":{"runStrategy":"Always"}}`)
}

// VMStopPatch returns the JSON patch for stopping a VM.
func VMStopPatch() []byte {
	return []byte(`{"spec":{"runStrategy":"Halted"}}`)
}

func unstructuredToMaps(items []unstructured.Unstructured) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		result = append(result, item.Object)
	}
	return result
}

// marshalJSON is a helper that marshals to JSON bytes.
func marshalJSON(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

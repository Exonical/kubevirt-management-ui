package handlers

import (
	"encoding/json"
	"testing"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/models"
)

func TestVMStartPatch(t *testing.T) {
	patch := VMStartPatch()
	var obj map[string]interface{}
	if err := json.Unmarshal(patch, &obj); err != nil {
		t.Fatal(err)
	}
	spec, ok := obj["spec"].(map[string]interface{})
	if !ok {
		t.Fatal("expected spec field")
	}
	if spec["runStrategy"] != "Always" {
		t.Errorf("expected runStrategy=Always, got %v", spec["runStrategy"])
	}
}

func TestVMStopPatch(t *testing.T) {
	patch := VMStopPatch()
	var obj map[string]interface{}
	if err := json.Unmarshal(patch, &obj); err != nil {
		t.Fatal(err)
	}
	spec, ok := obj["spec"].(map[string]interface{})
	if !ok {
		t.Fatal("expected spec field")
	}
	if spec["runStrategy"] != "Halted" {
		t.Errorf("expected runStrategy=Halted, got %v", spec["runStrategy"])
	}
}

func TestBuildVMObject(t *testing.T) {
	req := models.VMCreateRequest{
		Name:        "test-vm",
		DisplayName: "Test VM",
		Namespace:   "default",
		Start:       true,
	}

	vm := buildVMObject(req)

	if vm.GetName() != "test-vm" {
		t.Errorf("expected name=test-vm, got %s", vm.GetName())
	}
	if vm.GetNamespace() != "default" {
		t.Errorf("expected namespace=default, got %s", vm.GetNamespace())
	}

	annotations := vm.GetAnnotations()
	if annotations["kubevirt-ui.io/display-name"] != "Test VM" {
		t.Errorf("expected display name annotation")
	}

	spec, ok := vm.Object["spec"].(map[string]interface{})
	if !ok {
		t.Fatal("expected spec")
	}
	if spec["runStrategy"] != "Always" {
		t.Errorf("expected runStrategy=Always for start=true")
	}
}

func TestBuildVMObjectStopped(t *testing.T) {
	req := models.VMCreateRequest{
		Name:      "stopped-vm",
		Namespace: "test-ns",
		Start:     false,
	}

	vm := buildVMObject(req)
	spec := vm.Object["spec"].(map[string]interface{})
	if spec["runStrategy"] != "Halted" {
		t.Errorf("expected runStrategy=Halted for start=false")
	}
}

package handlers

import (
	"testing"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/models"
)

func TestBuildDataVolumeHTTP(t *testing.T) {
	req := models.DataVolumeRequest{
		Name:         "test-dv",
		Namespace:    "default",
		Size:         "10Gi",
		StorageClass: "fast",
		Source: models.DVSource{
			Type: "http",
			URL:  "https://example.com/image.qcow2",
		},
	}

	dv := buildDataVolumeObjectForTest(req)

	if dv.GetName() != "test-dv" {
		t.Errorf("expected name=test-dv, got %s", dv.GetName())
	}
	if dv.GetNamespace() != "default" {
		t.Errorf("expected namespace=default, got %s", dv.GetNamespace())
	}

	spec, ok := dv.Object["spec"].(map[string]interface{})
	if !ok {
		t.Fatal("expected spec")
	}
	source, ok := spec["source"].(map[string]interface{})
	if !ok {
		t.Fatal("expected source in spec")
	}
	httpSource, ok := source["http"].(map[string]interface{})
	if !ok {
		t.Fatal("expected http source")
	}
	if httpSource["url"] != "https://example.com/image.qcow2" {
		t.Errorf("unexpected URL: %v", httpSource["url"])
	}
}

func TestBuildDataVolumePVC(t *testing.T) {
	req := models.DataVolumeRequest{
		Name:      "clone-dv",
		Namespace: "prod",
		Size:      "20Gi",
		Source: models.DVSource{
			Type:         "pvc",
			PVCName:      "source-pvc",
			PVCNamespace: "staging",
		},
	}

	dv := buildDataVolumeObjectForTest(req)
	spec := dv.Object["spec"].(map[string]interface{})
	source := spec["source"].(map[string]interface{})
	pvcSource, ok := source["pvc"].(map[string]interface{})
	if !ok {
		t.Fatal("expected pvc source")
	}
	if pvcSource["name"] != "source-pvc" {
		t.Errorf("expected pvc name=source-pvc, got %v", pvcSource["name"])
	}
	if pvcSource["namespace"] != "staging" {
		t.Errorf("expected pvc namespace=staging, got %v", pvcSource["namespace"])
	}
}

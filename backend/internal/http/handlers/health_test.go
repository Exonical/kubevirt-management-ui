package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/auth"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/config"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/models"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestHealthz(t *testing.T) {
	cfg := &config.Config{}
	provider := auth.NewProvider(cfg)
	h := NewHandler(cfg, nil, provider)

	r := gin.New()
	r.GET("/healthz", h.Healthz)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/healthz", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp models.HealthResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Status != "ok" {
		t.Errorf("expected status=ok, got %s", resp.Status)
	}
}

func TestReadyzWithoutK8s(t *testing.T) {
	cfg := &config.Config{}
	provider := auth.NewProvider(cfg)
	h := NewHandler(cfg, nil, provider)

	r := gin.New()
	r.GET("/readyz", h.Readyz)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/readyz", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503 without k8s client, got %d", w.Code)
	}
}

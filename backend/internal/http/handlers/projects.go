package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/models"
)

const (
	systemNamespace = "kubevirt-ui-system"
	projectsPrefix  = "kubevirt-ui-project-"
	profilePrefix   = "kubevirt-ui-profile-"
	templatePrefix  = "kubevirt-ui-template-"
)

// ListProjects lists projects stored as ConfigMaps.
func (h *Handler) ListProjects(c *gin.Context) {
	ctx := c.Request.Context()

	cms, err := h.k8sClient.Clientset.CoreV1().ConfigMaps(systemNamespace).List(ctx, metav1.ListOptions{
		LabelSelector: "kubevirt-ui.io/type=project",
	})
	if err != nil {
		c.JSON(http.StatusOK, []models.ProjectResponse{})
		return
	}

	projects := make([]models.ProjectResponse, 0, len(cms.Items))
	for _, cm := range cms.Items {
		var p models.ProjectResponse
		if data, ok := cm.Data["spec"]; ok {
			json.Unmarshal([]byte(data), &p)
		}
		if p.Name == "" {
			p.Name = cm.Name
		}
		projects = append(projects, p)
	}

	c.JSON(http.StatusOK, projects)
}

// CreateProject creates a project ConfigMap.
func (h *Handler) CreateProject(c *gin.Context) {
	ctx := c.Request.Context()

	var req models.ProjectResponse
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "validation_error", Message: err.Error(),
		})
		return
	}

	specJSON, _ := json.Marshal(req)
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      projectsPrefix + req.Name,
			Namespace: systemNamespace,
			Labels: map[string]string{
				"kubevirt-ui.io/type": "project",
			},
		},
		Data: map[string]string{
			"spec": string(specJSON),
		},
	}

	_, err := h.k8sClient.Clientset.CoreV1().ConfigMaps(systemNamespace).Create(ctx, cm, metav1.CreateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: fmt.Sprintf("Failed to create project: %v", err),
		})
		return
	}

	c.JSON(http.StatusCreated, req)
}

// GetProfile returns the user's profile stored in a ConfigMap.
func (h *Handler) GetProfile(c *gin.Context) {
	ctx := c.Request.Context()
	username := "dev" // Will be extracted from user context in production

	cm, err := h.k8sClient.Clientset.CoreV1().ConfigMaps(systemNamespace).Get(ctx, profilePrefix+username, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusOK, models.ProfileResponse{Username: username})
		return
	}

	var profile models.ProfileResponse
	if data, ok := cm.Data["spec"]; ok {
		json.Unmarshal([]byte(data), &profile)
	}
	if profile.Username == "" {
		profile.Username = username
	}

	c.JSON(http.StatusOK, profile)
}

// UpdateProfile updates the user's profile ConfigMap.
func (h *Handler) UpdateProfile(c *gin.Context) {
	ctx := c.Request.Context()
	username := "dev"

	var req models.ProfileResponse
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "validation_error", Message: err.Error(),
		})
		return
	}

	req.Username = username
	specJSON, _ := json.Marshal(req)

	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      profilePrefix + username,
			Namespace: systemNamespace,
			Labels: map[string]string{
				"kubevirt-ui.io/type": "profile",
			},
		},
		Data: map[string]string{
			"spec": string(specJSON),
		},
	}

	_, err := h.k8sClient.Clientset.CoreV1().ConfigMaps(systemNamespace).Get(ctx, cm.Name, metav1.GetOptions{})
	if err != nil {
		_, err = h.k8sClient.Clientset.CoreV1().ConfigMaps(systemNamespace).Create(ctx, cm, metav1.CreateOptions{})
	} else {
		_, err = h.k8sClient.Clientset.CoreV1().ConfigMaps(systemNamespace).Update(ctx, cm, metav1.UpdateOptions{})
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: "Failed to update profile",
		})
		return
	}

	c.JSON(http.StatusOK, req)
}

// ListTemplates lists VM templates stored as ConfigMaps.
func (h *Handler) ListTemplates(c *gin.Context) {
	ctx := c.Request.Context()

	cms, err := h.k8sClient.Clientset.CoreV1().ConfigMaps(systemNamespace).List(ctx, metav1.ListOptions{
		LabelSelector: "kubevirt-ui.io/type=template",
	})
	if err != nil {
		c.JSON(http.StatusOK, []models.TemplateResponse{})
		return
	}

	templates := make([]models.TemplateResponse, 0, len(cms.Items))
	for _, cm := range cms.Items {
		var t models.TemplateResponse
		if data, ok := cm.Data["spec"]; ok {
			json.Unmarshal([]byte(data), &t)
		}
		if t.Name == "" {
			t.Name = cm.Name
		}
		templates = append(templates, t)
	}

	c.JSON(http.StatusOK, templates)
}

// CreateTemplate creates a VM template ConfigMap.
func (h *Handler) CreateTemplate(c *gin.Context) {
	ctx := c.Request.Context()

	var req models.TemplateResponse
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "validation_error", Message: err.Error(),
		})
		return
	}

	specJSON, _ := json.Marshal(req)
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      templatePrefix + req.Name,
			Namespace: systemNamespace,
			Labels: map[string]string{
				"kubevirt-ui.io/type": "template",
			},
		},
		Data: map[string]string{
			"spec": string(specJSON),
		},
	}

	_, err := h.k8sClient.Clientset.CoreV1().ConfigMaps(systemNamespace).Create(ctx, cm, metav1.CreateOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "k8s_error", Message: fmt.Sprintf("Failed to create template: %v", err),
		})
		return
	}

	c.JSON(http.StatusCreated, req)
}

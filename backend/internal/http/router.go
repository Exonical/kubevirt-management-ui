package http

import (
	"github.com/gin-gonic/gin"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/auth"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/config"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/http/handlers"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/http/middleware"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/k8s"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/ws"
)

// NewRouter sets up the Gin engine with all routes.
func NewRouter(cfg *config.Config, k8sClient *k8s.Client, authProvider *auth.Provider) *gin.Engine {
	if cfg.LogLevel != "DEBUG" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORSMiddleware(cfg.CORSOrigins))

	h := handlers.NewHandler(cfg, k8sClient, authProvider)
	wsHandler := ws.NewHandler(cfg, k8sClient, authProvider)

	// Health endpoints (no auth)
	r.GET("/healthz", h.Healthz)
	r.GET("/readyz", h.Readyz)

	// API v1 group
	v1 := r.Group("/api/v1")
	{
		// Public endpoints (no auth required)
		v1.GET("/config", h.GetConfig)
		v1.GET("/auth/config", h.GetAuthConfig)
		v1.GET("/features", h.GetFeatures)
	}

	// Authenticated API endpoints
	authed := v1.Group("")
	authed.Use(middleware.AuthMiddleware(authProvider, cfg.AuthType))
	{
		// Namespaces
		authed.GET("/namespaces", h.ListNamespaces)

		// VMs (cluster-wide)
		authed.GET("/vms", h.ListVMs)

		// VMs (namespaced)
		authed.GET("/namespaces/:namespace/vms", h.ListVMs)
		authed.POST("/namespaces/:namespace/vms", h.CreateVM)
		authed.GET("/namespaces/:namespace/vms/:name", h.GetVM)
		authed.PUT("/namespaces/:namespace/vms/:name", h.UpdateVM)
		authed.DELETE("/namespaces/:namespace/vms/:name", h.DeleteVM)

		// VM actions
		authed.POST("/namespaces/:namespace/vms/:name/start", h.StartVM)
		authed.POST("/namespaces/:namespace/vms/:name/stop", h.StopVM)
		authed.POST("/namespaces/:namespace/vms/:name/restart", h.RestartVM)
		authed.POST("/namespaces/:namespace/vms/:name/migrate", h.MigrateVM)

		// VMI
		authed.GET("/namespaces/:namespace/vmis/:name", h.GetVMI)

		// Storage
		authed.GET("/namespaces/:namespace/storage/datavolumes", h.ListDataVolumes)
		authed.POST("/namespaces/:namespace/storage/datavolumes", h.CreateDataVolume)
		authed.GET("/namespaces/:namespace/storage/pvcs", h.ListPVCs)
		authed.GET("/storageclasses", h.ListStorageClasses)

		// Cluster
		authed.GET("/cluster/status", h.GetClusterStatus)
		authed.GET("/cluster/nodes", h.ListNodes)

		// Network (Kube-OVN)
		authed.GET("/network/provider-networks", h.ListProviderNetworks)
		authed.GET("/network/vlans", h.ListVlans)
		authed.GET("/network/subnets", h.ListSubnets)

		// Projects
		authed.GET("/projects", h.ListProjects)
		authed.POST("/projects", h.CreateProject)

		// Profile
		authed.GET("/profile", h.GetProfile)
		authed.PUT("/profile", h.UpdateProfile)

		// Templates
		authed.GET("/templates", h.ListTemplates)
		authed.POST("/templates", h.CreateTemplate)
	}

	// WebSocket endpoints
	r.GET("/api/v1/watch/vms", wsHandler.WatchVMs)
	r.GET("/api/v1/namespaces/:namespace/vms/:name/console/vnc", wsHandler.VNCConsole)
	r.GET("/api/v1/namespaces/:namespace/vms/:name/console/serial", wsHandler.SerialConsole)

	return r
}

package main

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/auth"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/config"
	apphttp "github.com/Exonical/kubevirt-management-ui/backend/internal/http"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/k8s"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/version"
)

func main() {
	cfg := config.Load()

	// Configure structured logging
	var logLevel slog.Level
	switch strings.ToUpper(cfg.LogLevel) {
	case "DEBUG":
		logLevel = slog.LevelDebug
	case "WARNING", "WARN":
		logLevel = slog.LevelWarn
	case "ERROR":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel})))

	slog.Info("Starting KubeVirt Management UI Backend",
		"version", version.Version,
		"commit", version.GitCommit,
		"port", cfg.Port,
		"authType", cfg.AuthType,
	)

	// Initialize Kubernetes client
	var k8sClient *k8s.Client
	var err error

	k8sClient, err = k8s.NewClient(cfg.Kubeconfig, cfg.K8sInCluster)
	if err != nil {
		slog.Warn("Kubernetes client initialization failed - running in degraded mode", "error", err)
		// Allow startup without K8s for development
	}

	// Initialize auth provider
	authProvider := auth.NewProvider(cfg)

	// Create router
	router := apphttp.NewRouter(cfg, k8sClient, authProvider)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Port)
	slog.Info("Server listening", "address", addr)

	if err := router.Run(addr); err != nil {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}

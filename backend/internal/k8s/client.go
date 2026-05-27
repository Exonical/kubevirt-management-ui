package k8s

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// Client wraps Kubernetes typed and dynamic clients.
type Client struct {
	Clientset     kubernetes.Interface
	DynamicClient dynamic.Interface
	Config        *rest.Config
}

// NewClient creates a Kubernetes client using the provided configuration.
func NewClient(kubeconfig string, inCluster bool) (*Client, error) {
	var cfg *rest.Config
	var err error

	switch {
	case inCluster || isInCluster():
		slog.Info("Using in-cluster Kubernetes configuration")
		cfg, err = rest.InClusterConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to load in-cluster config: %w", err)
		}

	case kubeconfig != "":
		slog.Info("Using kubeconfig", "path", kubeconfig)
		cfg, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			return nil, fmt.Errorf("failed to load kubeconfig %s: %w", kubeconfig, err)
		}

	default:
		// Try default kubeconfig location
		home, _ := os.UserHomeDir()
		defaultPath := filepath.Join(home, ".kube", "config")
		if _, statErr := os.Stat(defaultPath); statErr == nil {
			slog.Info("Using default kubeconfig", "path", defaultPath)
			cfg, err = clientcmd.BuildConfigFromFlags("", defaultPath)
			if err != nil {
				return nil, fmt.Errorf("failed to load default kubeconfig: %w", err)
			}
		} else {
			return nil, fmt.Errorf("no kubeconfig found and not running in-cluster")
		}
	}

	clientset, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kubernetes clientset: %w", err)
	}

	dynClient, err := dynamic.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create dynamic client: %w", err)
	}

	slog.Info("Kubernetes client initialized successfully")
	return &Client{
		Clientset:     clientset,
		DynamicClient: dynClient,
		Config:        cfg,
	}, nil
}

// isInCluster checks if we're running inside a Kubernetes pod.
func isInCluster() bool {
	_, err := os.Stat("/var/run/secrets/kubernetes.io/serviceaccount/token")
	return err == nil
}

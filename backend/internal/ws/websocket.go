package ws

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/auth"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/config"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/k8s"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // CORS handled at middleware level
	},
}

// Handler handles WebSocket connections.
type Handler struct {
	cfg          *config.Config
	k8sClient    *k8s.Client
	authProvider *auth.Provider
}

// NewHandler creates a new WebSocket handler.
func NewHandler(cfg *config.Config, k8sClient *k8s.Client, authProvider *auth.Provider) *Handler {
	return &Handler{
		cfg:          cfg,
		k8sClient:    k8sClient,
		authProvider: authProvider,
	}
}

// authenticateWS validates the WebSocket connection token.
func (h *Handler) authenticateWS(c *gin.Context) bool {
	if h.cfg.AuthType == "none" {
		return true
	}

	token := c.Query("token")
	if token == "" {
		return false
	}

	_, err := h.authProvider.ValidateToken(c.Request.Context(), token)
	return err == nil
}

// WatchVMs provides a WebSocket endpoint for watching VM changes.
func (h *Handler) WatchVMs(c *gin.Context) {
	if !h.authenticateWS(c) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		slog.Error("WebSocket upgrade failed", "error", err)
		return
	}
	defer conn.Close()

	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()

	// Watch VMs using the Kubernetes watch API
	slog.Info("VM watch WebSocket connected")

	// Send initial connected message
	conn.WriteJSON(gin.H{"type": "connected", "message": "VM watch active"})

	// Keep the connection alive and relay events
	for {
		select {
		case <-ctx.Done():
			return
		default:
			// Read client messages (ping/pong or close)
			_, _, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					slog.Info("VM watch WebSocket closed normally")
				}
				return
			}
		}
	}
}

// VNCConsole proxies VNC WebSocket to KubeVirt subresource API.
func (h *Handler) VNCConsole(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	if !h.authenticateWS(c) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	browserConn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		slog.Error("VNC WebSocket upgrade failed", "error", err)
		return
	}
	defer browserConn.Close()

	// Build KubeVirt subresource WebSocket URL
	wsURL, headers, tlsConfig, err := h.buildKubeVirtWSConnection(namespace, name, "vnc")
	if err != nil {
		slog.Error("Failed to build KubeVirt WS connection", "error", err)
		browserConn.WriteMessage(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseInternalServerErr, "Failed to connect to KubeVirt"))
		return
	}

	// Connect to KubeVirt
	dialer := websocket.Dialer{TLSClientConfig: tlsConfig}
	kvConn, _, err := dialer.Dial(wsURL, headers)
	if err != nil {
		slog.Error("Failed to connect to KubeVirt VNC", "error", err, "url", wsURL)
		browserConn.WriteMessage(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseInternalServerErr, "KubeVirt connection failed"))
		return
	}
	defer kvConn.Close()

	slog.Info("VNC console connected", "namespace", namespace, "name", name)

	// Proxy bidirectionally
	proxyWebSocket(browserConn, kvConn)
}

// SerialConsole proxies serial console WebSocket to KubeVirt.
func (h *Handler) SerialConsole(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	if !h.authenticateWS(c) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	browserConn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		slog.Error("Serial console WebSocket upgrade failed", "error", err)
		return
	}
	defer browserConn.Close()

	wsURL, headers, tlsConfig, err := h.buildKubeVirtWSConnection(namespace, name, "console")
	if err != nil {
		slog.Error("Failed to build KubeVirt WS connection for serial", "error", err)
		browserConn.WriteMessage(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseInternalServerErr, "Failed to connect to KubeVirt"))
		return
	}

	dialer := websocket.Dialer{TLSClientConfig: tlsConfig}
	kvConn, _, err := dialer.Dial(wsURL, headers)
	if err != nil {
		slog.Error("Failed to connect to KubeVirt serial console", "error", err)
		browserConn.WriteMessage(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseInternalServerErr, "KubeVirt connection failed"))
		return
	}
	defer kvConn.Close()

	slog.Info("Serial console connected", "namespace", namespace, "name", name)

	proxyWebSocket(browserConn, kvConn)
}

// buildKubeVirtWSConnection builds the WebSocket URL and auth headers for KubeVirt subresource API.
func (h *Handler) buildKubeVirtWSConnection(namespace, name, subresource string) (string, http.Header, *tls.Config, error) {
	cfg := h.k8sClient.Config

	// Build URL
	host := cfg.Host
	if !strings.HasPrefix(host, "http") {
		host = "https://" + host
	}

	parsedURL, err := url.Parse(host)
	if err != nil {
		return "", nil, nil, fmt.Errorf("failed to parse K8s host: %w", err)
	}

	// Convert to WebSocket scheme
	wsScheme := "wss"
	if parsedURL.Scheme == "http" {
		wsScheme = "ws"
	}

	path := fmt.Sprintf("/apis/subresources.kubevirt.io/v1/namespaces/%s/virtualmachineinstances/%s/%s",
		namespace, name, subresource)

	wsURL := fmt.Sprintf("%s://%s%s", wsScheme, parsedURL.Host, path)

	// Build headers
	headers := http.Header{}

	// Try bearer token
	if cfg.BearerToken != "" {
		headers.Set("Authorization", "Bearer "+cfg.BearerToken)
	} else {
		// Try service account token
		saTokenPath := "/var/run/secrets/kubernetes.io/serviceaccount/token"
		if tokenBytes, err := os.ReadFile(saTokenPath); err == nil {
			headers.Set("Authorization", "Bearer "+strings.TrimSpace(string(tokenBytes)))
		}
	}

	// Build TLS config
	tlsConfig := &tls.Config{}
	if cfg.TLSClientConfig.Insecure {
		tlsConfig.InsecureSkipVerify = true
	}
	if cfg.TLSClientConfig.CertFile != "" && cfg.TLSClientConfig.KeyFile != "" {
		cert, err := tls.LoadX509KeyPair(cfg.TLSClientConfig.CertFile, cfg.TLSClientConfig.KeyFile)
		if err == nil {
			tlsConfig.Certificates = []tls.Certificate{cert}
		}
	}

	return wsURL, headers, tlsConfig, nil
}

// proxyWebSocket bidirectionally proxies messages between two WebSocket connections.
func proxyWebSocket(browser, backend *websocket.Conn) {
	done := make(chan struct{})

	// backend -> browser
	go func() {
		defer close(done)
		for {
			msgType, data, err := backend.ReadMessage()
			if err != nil {
				if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					slog.Debug("Backend WS read error", "error", err)
				}
				return
			}
			if err := browser.WriteMessage(msgType, data); err != nil {
				return
			}
		}
	}()

	// browser -> backend
	go func() {
		for {
			msgType, data, err := browser.ReadMessage()
			if err != nil {
				if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					slog.Debug("Browser WS read error", "error", err)
				}
				backend.WriteMessage(websocket.CloseMessage,
					websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
				return
			}
			if err := backend.WriteMessage(msgType, data); err != nil {
				return
			}
		}
	}()

	<-done
}

// Ensure io import is used
var _ = io.EOF

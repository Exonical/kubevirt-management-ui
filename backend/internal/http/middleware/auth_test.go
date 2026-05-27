package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/auth"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/config"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestAuthMiddlewareNoAuth(t *testing.T) {
	cfg := &config.Config{AuthType: "none", AdminGroups: []string{"kubevirt-ui-admins"}}
	provider := auth.NewProvider(cfg)

	r := gin.New()
	r.Use(AuthMiddleware(provider, "none"))
	r.GET("/test", func(c *gin.Context) {
		user := GetUser(c)
		if user == nil {
			t.Error("expected user in context")
		}
		c.JSON(200, gin.H{"user": user.Username})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestAuthMiddlewareMissingHeader(t *testing.T) {
	cfg := &config.Config{AuthType: "oidc"}
	provider := auth.NewProvider(cfg)

	r := gin.New()
	r.Use(AuthMiddleware(provider, "oidc"))
	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, nil)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestAuthMiddlewareInvalidBearerFormat(t *testing.T) {
	cfg := &config.Config{AuthType: "token"}
	provider := auth.NewProvider(cfg)

	r := gin.New()
	r.Use(AuthMiddleware(provider, "token"))
	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, nil)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Basic abc123")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestCORSMiddleware(t *testing.T) {
	r := gin.New()
	r.Use(CORSMiddleware([]string{"http://localhost:3000"}))
	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, nil)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("OPTIONS", "/test", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204 for OPTIONS, got %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Errorf("expected CORS origin header")
	}
}

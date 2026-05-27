package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/auth"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/models"
)

const UserContextKey = "user"

// AuthMiddleware validates bearer tokens and injects the user into the context.
func AuthMiddleware(provider *auth.Provider, authType string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if authType == "none" {
			// Development mode: inject a dev user
			slog.Debug("Auth disabled (AUTH_TYPE=none), injecting dev user")
			c.Set(UserContextKey, &models.User{
				ID:       "dev-user",
				Email:    "dev@localhost",
				Username: "dev",
				Groups:   []string{"kubevirt-ui-admins"},
			})
			c.Next()
			return
		}

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "unauthorized", Message: "Authorization header required",
			})
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == authHeader {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "unauthorized", Message: "Bearer token required",
			})
			return
		}

		user, err := provider.ValidateToken(c.Request.Context(), token)
		if err != nil {
			slog.Warn("Token validation failed", "error", err.Error())
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "unauthorized", Message: "Invalid or expired token",
			})
			return
		}

		c.Set(UserContextKey, user)
		c.Next()
	}
}

// GetUser extracts the authenticated user from the gin context.
func GetUser(c *gin.Context) *models.User {
	val, exists := c.Get(UserContextKey)
	if !exists {
		return nil
	}
	user, ok := val.(*models.User)
	if !ok {
		return nil
	}
	return user
}

// CORSMiddleware adds CORS headers.
func CORSMiddleware(origins []string) gin.HandlerFunc {
	allowAll := len(origins) == 1 && origins[0] == "*"
	originSet := make(map[string]struct{}, len(origins))
	for _, o := range origins {
		originSet[o] = struct{}{}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")

		if allowAll {
			c.Header("Access-Control-Allow-Origin", "*")
		} else if _, ok := originSet[origin]; ok {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

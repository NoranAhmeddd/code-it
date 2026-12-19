package middleware

import (
	"net/http"
	"strings"

	"github.com/NoranAhmeddd/code-it/backend/internal/response"
	"github.com/gin-gonic/gin"
)

const (
	ContextUsernameKey = "auth_username"
	ContextRoleKey     = "auth_role"
)

// RequireGinAuth enforces caller identity headers (X-Username / X-User) on Gin routes.
func RequireGinAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		username := strings.TrimSpace(c.GetHeader("X-Username"))
		if username == "" {
			username = strings.TrimSpace(c.GetHeader("X-User"))
		}
		if username == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorEnvelope{
				Error: response.ErrorBody{
					Code:    "unauthorized",
					Message: "Authentication required",
				},
			})
			return
		}

		role := strings.TrimSpace(c.GetHeader("X-User-Role"))
		if role == "" {
			role = strings.TrimSpace(c.GetHeader("X-Role"))
		}
		if role == "" {
			role = "User"
		}

		c.Set(ContextUsernameKey, username)
		c.Set(ContextRoleKey, role)
		c.Next()
	}
}

// RequireProfileOwnerOrAdmin ensures the authenticated user matches the target
// route parameter (case-insensitive) or holds the Admin role.
func RequireProfileOwnerOrAdmin(paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authUser := strings.TrimSpace(c.GetString(ContextUsernameKey))
		if authUser == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorEnvelope{
				Error: response.ErrorBody{
					Code:    "unauthorized",
					Message: "Authentication required",
				},
			})
			return
		}

		targetUser := strings.TrimSpace(c.Param(paramName))
		authRole := strings.TrimSpace(c.GetString(ContextRoleKey))
		if strings.EqualFold(authUser, targetUser) || strings.EqualFold(authRole, "admin") {
			c.Next()
			return
		}

		c.AbortWithStatusJSON(http.StatusForbidden, response.ErrorEnvelope{
			Error: response.ErrorBody{
				Code:    "forbidden",
				Message: "You are not authorized to update this user profile",
			},
		})
	}
}

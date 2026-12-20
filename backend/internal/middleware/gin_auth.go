package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
	"github.com/gin-gonic/gin"
)

const (
	ContextUsernameKey = "auth_username"
	ContextRoleKey     = "auth_role"
)

// RequireGinAuth enforces caller identity headers (X-Username / X-User) on Gin routes.
func RequireGinAuth() gin.HandlerFunc {
	return RequireGinAuthWithJWT(nil, nil)
}

// RequireGinAuthWithJWT authenticates Gin routes via Bearer JWT (loading the user's
// current role from the database) and falls back to X-Username/X-User headers if no Bearer token is present.
func RequireGinAuthWithJWT(verifier TokenVerifier, lookup AuthUserLookup) gin.HandlerFunc {
	return func(c *gin.Context) {
		if authHeader := strings.TrimSpace(c.GetHeader("Authorization")); authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				c.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorEnvelope{
					Error: response.ErrorBody{Code: "unauthorized", Message: "Invalid authorization header format"},
				})
				return
			}
			if verifier == nil || lookup == nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, response.ErrorEnvelope{
					Error: response.ErrorBody{Code: "internal_error", Message: "Authentication service is not configured"},
				})
				return
			}
			userID, err := verifier.VerifyToken(parts[1])
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorEnvelope{
					Error: response.ErrorBody{Code: "unauthorized", Message: "Invalid or expired token"},
				})
				return
			}
			user, err := lookup.GetAuthUserByID(c.Request.Context(), userID)
			if err != nil {
				if errors.Is(err, repository.ErrNilDB) {
					c.AbortWithStatusJSON(http.StatusServiceUnavailable, response.ErrorEnvelope{
						Error: response.ErrorBody{Code: "database_unavailable", Message: "SQL Server connection is unavailable"},
					})
					return
				}
				c.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorEnvelope{
					Error: response.ErrorBody{Code: "unauthorized", Message: "User account not found"},
				})
				return
			}
			if !user.IsActive {
				c.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorEnvelope{
					Error: response.ErrorBody{Code: "unauthorized", Message: "User account is disabled"},
				})
				return
			}

			c.Set(ContextUsernameKey, user.Username)
			c.Set(ContextRoleKey, user.Role)
			c.Next()
			return
		}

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

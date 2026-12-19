package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

type contextKey string

const authUserContextKey contextKey = "auth_user"

// TokenVerifier validates a bearer token and returns the authenticated user ID.
type TokenVerifier interface {
	VerifyToken(token string) (int64, error)
}

// AuthUserLookup retrieves the user and their current role from the database.
type AuthUserLookup interface {
	GetAuthUserByID(ctx context.Context, userID int64) (*model.AuthUser, error)
}

// WithAuthenticatedUser stores the authenticated user in the request context.
func WithAuthenticatedUser(ctx context.Context, user *model.AuthUser) context.Context {
	return context.WithValue(ctx, authUserContextKey, user)
}

// UserFromContext retrieves the authenticated user from the request context.
func UserFromContext(ctx context.Context) (*model.AuthUser, bool) {
	user, ok := ctx.Value(authUserContextKey).(*model.AuthUser)
	return user, ok && user != nil
}

// Authenticate validates the Bearer token and loads the user's actual role from the database.
func Authenticate(verifier TokenVerifier, lookup AuthUserLookup) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" {
				response.Error(w, http.StatusUnauthorized, "unauthorized", "Authorization header is required")
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				response.Error(w, http.StatusUnauthorized, "unauthorized", "Invalid authorization header format")
				return
			}

			if verifier == nil || lookup == nil {
				response.Error(w, http.StatusInternalServerError, "internal_error", "Authentication service is not configured")
				return
			}

			userID, err := verifier.VerifyToken(parts[1])
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "unauthorized", "Invalid or expired token")
				return
			}

			user, err := lookup.GetAuthUserByID(r.Context(), userID)
			if err != nil {
				if errors.Is(err, repository.ErrNilDB) {
					response.Error(w, http.StatusServiceUnavailable, "database_unavailable", "SQL Server connection is unavailable")
					return
				}
				if errors.Is(err, repository.ErrNotFound) {
					response.Error(w, http.StatusUnauthorized, "unauthorized", "User account not found")
					return
				}
				response.FromError(w, "authenticate user", err)
				return
			}

			if !user.IsActive {
				response.Error(w, http.StatusUnauthorized, "unauthorized", "User account is disabled")
				return
			}

			ctx := WithAuthenticatedUser(r.Context(), user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole enforces that the authenticated user holds one of the specified roles (case-insensitive).
func RequireRole(allowedRoles ...string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := UserFromContext(r.Context())
			if !ok {
				response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
				return
			}

			for _, allowed := range allowedRoles {
				if model.RolesEqual(user.Role, allowed) {
					next.ServeHTTP(w, r)
					return
				}
			}

			response.Error(w, http.StatusForbidden, "forbidden", "Insufficient permissions")
		})
	}
}

// RequireAdmin restricts access to users with the Admin role only.
func RequireAdmin() Middleware {
	return RequireRole(model.RoleAdmin)
}

// OptionalAuthenticate attaches the authenticated user to the request context if a valid
// Bearer token is provided, but allows unauthenticated requests to proceed.
func OptionalAuthenticate(verifier TokenVerifier, lookup AuthUserLookup) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" || verifier == nil || lookup == nil {
				next.ServeHTTP(w, r)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				next.ServeHTTP(w, r)
				return
			}

			userID, err := verifier.VerifyToken(parts[1])
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			user, err := lookup.GetAuthUserByID(r.Context(), userID)
			if err != nil || !user.IsActive {
				next.ServeHTTP(w, r)
				return
			}

			ctx := WithAuthenticatedUser(r.Context(), user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGinAuthAndOwnershipMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.PUT("/users/:username", RequireGinAuth(), RequireProfileOwnerOrAdmin("username"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	t.Run("missing auth header returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/users/ahmed_cp", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got %d, want 401", rec.Code)
		}
	})

	t.Run("different user returns 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/users/ahmed_cp", nil)
		req.Header.Set("X-Username", "other_user")
		req.Header.Set("X-User-Role", "User")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("got %d, want 403", rec.Code)
		}
	})

	t.Run("owner user returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/users/ahmed_cp", nil)
		req.Header.Set("X-Username", "Ahmed_CP")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want 200", rec.Code)
		}
	})

	t.Run("admin user returns 200 for another user", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/users/ahmed_cp", nil)
		req.Header.Set("X-Username", "admin_demo")
		req.Header.Set("X-User-Role", "Admin")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want 200", rec.Code)
		}
	})
}

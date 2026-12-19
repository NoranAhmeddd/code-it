package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NoranAhmeddd/code-it/backend/internal/config"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

func TestRouterHealthAndFallbacks(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{
			CORSOrigin: "http://localhost:5173",
		},
	}
	h := New(cfg, nil)

	t.Run("GET /api/health returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
			t.Fatalf("expected CORS header http://localhost:5173, got %q", got)
		}
	})

	t.Run("GET /api/health/db returns 503 when db is nil", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/health/db", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("got status %d, want 503", rec.Code)
		}
		var body response.ErrorEnvelope
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("expected JSON error body: %v", err)
		}
		if body.Error.Code != "database_unavailable" {
			t.Fatalf("got code %q, want database_unavailable", body.Error.Code)
		}
	})

	t.Run("unknown route returns JSON 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/unknown", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("got status %d, want 404", rec.Code)
		}
		var body response.ErrorEnvelope
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("expected JSON error body: %v", err)
		}
		if body.Error.Code != "not_found" {
			t.Fatalf("got code %q, want not_found", body.Error.Code)
		}
	})

	t.Run("problemset and leaderboard routes are wired", func(t *testing.T) {
		endpoints := []string{
			"/api/problems",
			"/api/problems/DEMO001",
			"/api/tags",
			"/api/leaderboard",
			"/api/rankings",
			"/api/rankings/ahmed_cp",
			"/api/users/ahmed_cp/rating-history",
			"/api/contests",
			"/api/contests/DEMO-CF-001",
			"/api/contests/DEMO-CF-001/standings",
			"/api/contests/DEMO-CF-001/participants",
			"/api/blogs",
			"/api/blogs/1",
			"/api/blogs/1/comments",
			"/api/problems/DEMO001/editorial",
			"/api/submissions",
		}
		for _, ep := range endpoints {
			req := httptest.NewRequest(http.MethodGet, ep, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("%s with nil db: got status %d, want 503", ep, rec.Code)
			}
		}

		mutationRoutes := []struct {
			method     string
			path       string
			body       string
			wantStatus int
		}{
			{http.MethodPost, "/api/contests/DEMO-CF-001/recalculate", "", http.StatusUnauthorized},
			{http.MethodPost, "/api/contests/DEMO-CF-001/register", "", http.StatusUnauthorized},
			{http.MethodDelete, "/api/contests/DEMO-CF-001/register", "", http.StatusUnauthorized},
			{http.MethodPost, "/api/ws/ticket", "", http.StatusUnauthorized},
			{http.MethodGet, "/api/ws/contests/DEMO-CF-001", "", http.StatusUnauthorized},
			{http.MethodGet, "/ws/contests/DEMO-CF-001", "", http.StatusUnauthorized},
			{http.MethodPost, "/api/blogs", "", http.StatusUnauthorized},
			{http.MethodPut, "/api/blogs/1", "", http.StatusUnauthorized},
			{http.MethodPatch, "/api/blogs/1/status", "", http.StatusUnauthorized},
			{http.MethodDelete, "/api/blogs/1", "", http.StatusUnauthorized},
			{http.MethodPost, "/api/blogs/1/comments", "", http.StatusUnauthorized},
			{http.MethodDelete, "/api/blogs/1/comments/1", "", http.StatusUnauthorized},
			{http.MethodPost, "/api/problems/DEMO001/editorial", "", http.StatusUnauthorized},
			{http.MethodPut, "/api/problems/DEMO001/editorial", "", http.StatusUnauthorized},
			{http.MethodDelete, "/api/problems/DEMO001/editorial", "", http.StatusUnauthorized},
			{http.MethodPost, "/api/submissions", `{"username":"ahmed_cp","problem_code":"DEMO001","language":"C++","source_code":"int main(){}"}`, http.StatusServiceUnavailable},
			{http.MethodPatch, "/api/submissions/1/judge", `{"verdict":"AC","passed_test_cases":3,"total_test_cases":3}`, http.StatusServiceUnavailable},
		}
		for _, tc := range mutationRoutes {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("%s %s with nil db: got status %d, want %d (body=%s)", tc.method, tc.path, rec.Code, tc.wantStatus, rec.Body.String())
			}
		}

		badRoutes := []string{
			"/api/problems?page=0",
			"/api/leaderboard?sort=invalid",
		}
		for _, ep := range badRoutes {
			req := httptest.NewRequest(http.MethodGet, ep, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: got status %d, want 400", ep, rec.Code)
			}
		}
	})

	t.Run("Gin user profile routes are wired with auth and do not break existing routes", func(t *testing.T) {
		// Public profile retrieval route hits Gin handler -> 503 with nil DB
		req := httptest.NewRequest(http.MethodGet, "/api/users/ahmed_cp", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("GET /api/users/ahmed_cp with nil db: got %d, want 503", rec.Code)
		}

		// Protected /api/profile without token -> 401
		req = httptest.NewRequest(http.MethodGet, "/api/profile", nil)
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET /api/profile without auth: got %d, want 401", rec.Code)
		}

		// Protected PATCH /api/users/ahmed_cp with different user -> 403
		req = httptest.NewRequest(http.MethodPatch, "/api/users/ahmed_cp", strings.NewReader(`{"bio":"hi"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Username", "other_user")
		req.Header.Set("X-User-Role", "User")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("PATCH /api/users/ahmed_cp by non-owner: got %d, want 403", rec.Code)
		}

		// Protected PATCH /api/users/ahmed_cp by owner with valid payload -> 503 (nil DB)
		req = httptest.NewRequest(http.MethodPatch, "/api/users/ahmed_cp", strings.NewReader(`{"bio":"hi"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Username", "ahmed_cp")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("PATCH /api/users/ahmed_cp by owner with nil db: got %d, want 503", rec.Code)
		}

		// Gin contest rating routes
		req = httptest.NewRequest(http.MethodGet, "/api/contests/DEMO-CF-001/ratings", nil)
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("GET /api/contests/DEMO-CF-001/ratings with nil db: got %d, want 503", rec.Code)
		}

		req = httptest.NewRequest(http.MethodPost, "/api/contests/DEMO-CF-001/ratings", nil)
		req.Header.Set("X-Username", "admin_demo")
		req.Header.Set("X-User-Role", "Admin")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("POST /api/contests/DEMO-CF-001/ratings with nil db: got %d, want 503", rec.Code)
		}

		// Gin user stats & activity routes
		req = httptest.NewRequest(http.MethodGet, "/api/users/ahmed_cp/stats", nil)
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("GET /api/users/ahmed_cp/stats with nil db: got %d, want 503", rec.Code)
		}

		req = httptest.NewRequest(http.MethodGet, "/api/users/ahmed_cp/activity", nil)
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("GET /api/users/ahmed_cp/activity with nil db: got %d, want 503", rec.Code)
		}

		req = httptest.NewRequest(http.MethodGet, "/api/dashboard/stats", nil)
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET /api/dashboard/stats without auth: got %d, want 401", rec.Code)
		}

		// Gin friendship routes
		req = httptest.NewRequest(http.MethodGet, "/api/friends", nil)
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET /api/friends without auth: got %d, want 401", rec.Code)
		}

		req = httptest.NewRequest(http.MethodGet, "/api/users/ahmed_cp/friends", nil)
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("GET /api/users/ahmed_cp/friends with nil db: got %d, want 503", rec.Code)
		}
	})
}

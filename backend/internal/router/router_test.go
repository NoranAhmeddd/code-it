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
			"/api/ws/contests/DEMO-CF-001",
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
			method string
			path   string
			body   string
		}{
			{http.MethodPost, "/api/contests/DEMO-CF-001/recalculate", ""},
			{http.MethodPost, "/api/contests/DEMO-CF-001/register", `{"username":"ahmed_cp"}`},
			{http.MethodPost, "/api/submissions", `{"username":"ahmed_cp","problem_code":"DEMO001","language":"C++","source_code":"int main(){}"}`},
			{http.MethodPatch, "/api/submissions/1/judge", `{"verdict":"AC","passed_test_cases":3,"total_test_cases":3}`},
		}
		for _, tc := range mutationRoutes {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("%s %s with nil db: got status %d, want 503 (body=%s)", tc.method, tc.path, rec.Code, rec.Body.String())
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
}

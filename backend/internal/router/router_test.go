package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
}

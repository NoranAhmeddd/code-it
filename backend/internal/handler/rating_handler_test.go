package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/gin-gonic/gin"
)

type fakeRatingCoordinator struct {
	result *model.ContestRatingResult
	err    error
}

func (f *fakeRatingCoordinator) FinalizeContestRatings(_ context.Context, _ string) (*model.ContestRatingResult, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.result, nil
}

func (f *fakeRatingCoordinator) GetContestRatings(_ context.Context, _ string) (*model.ContestRatingResult, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.result, nil
}

func TestRatingHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	sample := &model.ContestRatingResult{
		ContestID:   1,
		ContestCode: "DEMO-CF-001",
		ContestName: "Alpha Round #1",
		Updates: []model.ContestRatingUpdate{
			{UserID: 1, Username: "alice", Rank: 1, OldRating: 1500, NewRating: 1516, Change: 16, MaxRating: 1516},
		},
	}

	setup := func(coord ContestRatingCoordinator) *gin.Engine {
		r := gin.New()
		h := NewRatingHandler(coord)
		auth := middleware.RequireGinAuth()
		r.GET("/api/contests/:id/ratings", h.GetContestRatings)
		r.POST("/api/contests/:id/ratings", auth, h.FinalizeContestRatings)
		return r
	}

	t.Run("GET /api/contests/:id/ratings returns 200", func(t *testing.T) {
		r := setup(&fakeRatingCoordinator{result: sample})
		req := httptest.NewRequest(http.MethodGet, "/api/contests/DEMO-CF-001/ratings", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want 200", rec.Code)
		}
		var got model.ContestRatingResult
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(got.Updates) != 1 || got.Updates[0].NewRating != 1516 {
			t.Fatalf("unexpected body: %+v", got)
		}
	})

	t.Run("POST /api/contests/:id/ratings enforces auth and role", func(t *testing.T) {
		r := setup(&fakeRatingCoordinator{result: sample})

		// Unauthenticated -> 401
		req := httptest.NewRequest(http.MethodPost, "/api/contests/DEMO-CF-001/ratings", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got %d, want 401", rec.Code)
		}

		// Regular user -> 403
		req = httptest.NewRequest(http.MethodPost, "/api/contests/DEMO-CF-001/ratings", nil)
		req.Header.Set("X-Username", "ahmed_cp")
		req.Header.Set("X-User-Role", "User")
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("got %d, want 403", rec.Code)
		}

		// Admin -> 200
		req = httptest.NewRequest(http.MethodPost, "/api/contests/DEMO-CF-001/ratings", nil)
		req.Header.Set("X-Username", "admin_demo")
		req.Header.Set("X-User-Role", "Admin")
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want 200", rec.Code)
		}
	})

	t.Run("POST /api/contests/:id/ratings returns 409 when already rated", func(t *testing.T) {
		r := setup(&fakeRatingCoordinator{err: repository.ErrContestAlreadyRated})
		req := httptest.NewRequest(http.MethodPost, "/api/contests/DEMO-CF-001/ratings", nil)
		req.Header.Set("X-Username", "admin_demo")
		req.Header.Set("X-User-Role", "Admin")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusConflict {
			t.Fatalf("got %d, want 409", rec.Code)
		}
	})
}

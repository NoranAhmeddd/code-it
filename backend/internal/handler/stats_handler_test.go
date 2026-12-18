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

type fakeStatsProvider struct {
	stats    *model.UserStatsResponse
	activity *model.UserActivityResponse
	err      error
}

func (f *fakeStatsProvider) GetUserStats(_ context.Context, username string) (*model.UserStatsResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	cp := *f.stats
	cp.Username = username
	return &cp, nil
}

func (f *fakeStatsProvider) GetUserActivity(_ context.Context, username string, days int) (*model.UserActivityResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	cp := *f.activity
	cp.Username = username
	cp.Days = days
	return &cp, nil
}

func TestStatsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	provider := &fakeStatsProvider{
		stats: &model.UserStatsResponse{
			UserID:              4,
			Username:            "ahmed_cp",
			TotalSubmissions:    20,
			AcceptedSubmissions: 15,
			AcceptanceRate:      75,
			ProblemsSolved:      12,
			VerdictStats: []model.VerdictStat{
				{Verdict: "AC", Count: 15, Percentage: 75},
				{Verdict: "WA", Count: 5, Percentage: 25},
			},
		},
		activity: &model.UserActivityResponse{
			UserID:              4,
			Username:            "ahmed_cp",
			Days:                30,
			TotalSubmissions:    20,
			AcceptedSubmissions: 15,
			ProblemsSolved:      12,
			ActiveDays:          5,
		},
	}

	setup := func(p UserStatsProvider) *gin.Engine {
		r := gin.New()
		h := NewStatsHandler(p)
		auth := middleware.RequireGinAuth()
		r.GET("/api/users/:username/stats", h.GetUserStats)
		r.GET("/api/users/:username/activity", h.GetUserActivity)
		r.GET("/api/dashboard/stats", auth, h.GetDashboardStats)
		return r
	}

	t.Run("GET /api/users/:username/stats returns user stats", func(t *testing.T) {
		r := setup(provider)
		req := httptest.NewRequest(http.MethodGet, "/api/users/ahmed_cp/stats", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want 200", rec.Code)
		}
		var got model.UserStatsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got.TotalSubmissions != 20 || got.AcceptedSubmissions != 15 || got.ProblemsSolved != 12 {
			t.Fatalf("unexpected stats: %+v", got)
		}
	})

	t.Run("GET /api/users/:username/activity validates days and returns activity", func(t *testing.T) {
		r := setup(provider)

		req := httptest.NewRequest(http.MethodGet, "/api/users/ahmed_cp/activity?days=0", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("invalid days: got %d, want 400", rec.Code)
		}

		req = httptest.NewRequest(http.MethodGet, "/api/users/ahmed_cp/activity?days=30", nil)
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want 200", rec.Code)
		}
	})

	t.Run("GET /api/dashboard/stats enforces auth and returns caller stats", func(t *testing.T) {
		r := setup(provider)

		req := httptest.NewRequest(http.MethodGet, "/api/dashboard/stats", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got %d, want 401", rec.Code)
		}

		req = httptest.NewRequest(http.MethodGet, "/api/dashboard/stats", nil)
		req.Header.Set("X-Username", "ahmed_cp")
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want 200", rec.Code)
		}
	})

	t.Run("returns 404 when user is not found", func(t *testing.T) {
		r := setup(&fakeStatsProvider{err: repository.ErrNotFound})
		req := httptest.NewRequest(http.MethodGet, "/api/users/unknown/stats", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("got %d, want 404", rec.Code)
		}
	})
}

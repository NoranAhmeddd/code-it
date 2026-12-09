package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
)

type fakeLeaderboardStore struct {
	gotParams   model.LeaderboardQueryParams
	listResp    *model.PaginatedLeaderboardResponse
	listErr     error
	historyResp *model.UserRatingInfoResponse
	historyErr  error
}

func (f *fakeLeaderboardStore) GetLeaderboard(_ context.Context, params model.LeaderboardQueryParams) (*model.PaginatedLeaderboardResponse, error) {
	f.gotParams = params
	return f.listResp, f.listErr
}

func (f *fakeLeaderboardStore) GetUserRatingHistory(_ context.Context, _ string) (*model.UserRatingInfoResponse, error) {
	return f.historyResp, f.historyErr
}

func TestLeaderboardHandler(t *testing.T) {
	t.Run("GET /api/leaderboard parses filters and returns rating changes", func(t *testing.T) {
		delta := 70
		store := &fakeLeaderboardStore{
			listResp: &model.PaginatedLeaderboardResponse{
				Items: []model.LeaderboardUser{
					{
						UserID:           4,
						Username:         "ahmed_cp",
						Rating:           1820,
						MaxRating:        1850,
						RankTitle:        "Expert",
						GlobalRank:       1,
						LastRatingChange: &delta,
					},
				},
				Pagination: model.PaginationMeta{Page: 1, Limit: 25, Total: 1, TotalPages: 1},
			},
		}
		h := NewLeaderboardHandlerWithStore(store)

		req := httptest.NewRequest(
			http.MethodGet,
			"/api/leaderboard?page=1&limit=25&search=ahmed&country=EG&min_rating=1500&max_rating=2200&rank_tier=expert&sort=rating&order=desc",
			nil,
		)
		rec := httptest.NewRecorder()
		h.GetLeaderboard(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want 200; body=%s", rec.Code, rec.Body.String())
		}
		if store.gotParams.Country != "EG" || store.gotParams.RankTier != "expert" || store.gotParams.Sort != "rating" {
			t.Fatalf("unexpected params: %+v", store.gotParams)
		}
		var body model.PaginatedLeaderboardResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if len(body.Items) != 1 || body.Items[0].LastRatingChange == nil || *body.Items[0].LastRatingChange != 70 {
			t.Fatalf("expected last_rating_change 70, got %+v", body.Items)
		}
	})

	t.Run("GET /api/leaderboard rejects invalid params", func(t *testing.T) {
		h := NewLeaderboardHandlerWithStore(&fakeLeaderboardStore{})
		badURLs := []string{
			"/api/leaderboard?page=-1",
			"/api/leaderboard?min_rating=2100&max_rating=1500",
			"/api/leaderboard?rank_tier=mythic",
			"/api/leaderboard?sort=bad_col",
			"/api/leaderboard?order=random",
			"/api/leaderboard?include_inactive=maybe",
		}
		for _, u := range badURLs {
			req := httptest.NewRequest(http.MethodGet, u, nil)
			rec := httptest.NewRecorder()
			h.GetLeaderboard(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: got status %d, want 400", u, rec.Code)
			}
		}
	})

	t.Run("GET /api/users/{username}/rating-history handles success and 404", func(t *testing.T) {
		delta := 70
		store := &fakeLeaderboardStore{
			historyResp: &model.UserRatingInfoResponse{
				UserID:           4,
				Username:         "ahmed_cp",
				Rating:           1820,
				MaxRating:        1850,
				RankTitle:        "Expert",
				MaxRankTitle:     "Expert",
				GlobalRank:       1,
				LastRatingChange: &delta,
				RatingHistory:    []model.RatingHistoryItem{{ContestCode: "DEMO-CF-001", OldRating: 1750, NewRating: 1820, Change: 70, Rank: 1}},
			},
		}
		h := NewLeaderboardHandlerWithStore(store)
		mux := http.NewServeMux()
		mux.HandleFunc("GET /api/users/{username}/rating-history", h.GetUserRatingHistory)

		req := httptest.NewRequest(http.MethodGet, "/api/users/ahmed_cp/rating-history", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want 200", rec.Code)
		}

		store.historyResp = nil
		store.historyErr = repository.ErrNotFound
		reqNotFound := httptest.NewRequest(http.MethodGet, "/api/users/missing_user/rating-history", nil)
		recNotFound := httptest.NewRecorder()
		mux.ServeHTTP(recNotFound, reqNotFound)
		if recNotFound.Code != http.StatusNotFound {
			t.Fatalf("got status %d, want 404", recNotFound.Code)
		}
	})
}

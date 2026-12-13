package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
	"github.com/gin-gonic/gin"
)

type fakeProfileStore struct {
	profiles map[string]*model.UserProfileResponse
}

func newFakeProfileStore() *fakeProfileStore {
	displayName := "Ahmed Hassan"
	bio := "Competitive programmer"
	country := "EG"
	return &fakeProfileStore{
		profiles: map[string]*model.UserProfileResponse{
			"ahmed_cp": {
				User: model.UserSummary{
					UserID:      4,
					Username:    "ahmed_cp",
					DisplayName: &displayName,
					Email:       "ahmed_cp@example.test",
					Role:        "User",
					IsActive:    true,
					Rating:      1820,
					MaxRating:   1850,
					CountryCode: &country,
					Bio:         &bio,
				},
				RatingHistory:            []model.RatingHistoryItem{},
				DailyActivity:            []model.DailyActivityItem{},
				SolvedRatingDistribution: []model.RatingDistributionBucket{},
				PastContests:             []model.PastContestItem{},
				FavoriteProblemCodes:     []string{},
				Submissions:              []model.Submission{},
			},
		},
	}
}

func (f *fakeProfileStore) GetUserProfile(_ context.Context, username string) (*model.UserProfileResponse, error) {
	p, ok := f.profiles[strings.ToLower(username)]
	if !ok {
		return nil, sql.ErrNoRows
	}
	copyP := *p
	return &copyP, nil
}

func (f *fakeProfileStore) UpdateUserProfile(_ context.Context, currentUsername string, req model.UpdateUserProfileRequest) (*model.UserProfileResponse, error) {
	key := strings.ToLower(currentUsername)
	p, ok := f.profiles[key]
	if !ok {
		return nil, sql.ErrNoRows
	}
	if req.Username != "" && !strings.EqualFold(req.Username, p.User.Username) {
		delete(f.profiles, key)
		p.User.Username = req.Username
		key = strings.ToLower(req.Username)
		f.profiles[key] = p
	}
	if req.Email != "" {
		p.User.Email = req.Email
	}
	if req.DisplayName != nil {
		p.User.DisplayName = req.DisplayName
	}
	if req.Bio != nil {
		p.User.Bio = req.Bio
	}
	if req.CountryCode != nil {
		p.User.CountryCode = req.CountryCode
	}
	if req.AvatarURL != nil {
		p.User.AvatarURL = req.AvatarURL
	}
	if req.University != nil {
		p.User.University = req.University
	}
	copyP := *p
	return &copyP, nil
}

func setupProfileTestRouter(store UserProfileStore) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewProfileHandlerWithStore(store)
	auth := middleware.RequireGinAuth()
	owner := middleware.RequireProfileOwnerOrAdmin("username")

	r.GET("/api/users/:username", h.GetProfile)
	r.PUT("/api/users/:username", auth, owner, h.UpdateProfile)
	r.PATCH("/api/users/:username", auth, owner, h.UpdateProfile)
	r.GET("/api/profile", auth, h.GetMyProfile)
	r.PATCH("/api/profile", auth, h.UpdateMyProfile)
	return r
}

func TestProfileHandler_RetrieveAndUpdate(t *testing.T) {
	store := newFakeProfileStore()
	r := setupProfileTestRouter(store)

	t.Run("GET /api/users/:username returns profile", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/users/ahmed_cp", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want 200 (body=%s)", rec.Code, rec.Body.String())
		}
		var got model.UserProfileResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal error: %v", err)
		}
		if got.User.Username != "ahmed_cp" {
			t.Fatalf("got username %q, want ahmed_cp", got.User.Username)
		}
	})

	t.Run("GET /api/users/:username returns 404 for unknown user", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/users/nobody", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("got %d, want 404", rec.Code)
		}
	})

	t.Run("GET /api/profile enforces authentication", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got %d, want 401", rec.Code)
		}

		req = httptest.NewRequest(http.MethodGet, "/api/profile", nil)
		req.Header.Set("X-Username", "ahmed_cp")
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want 200", rec.Code)
		}
	})

	t.Run("PATCH /api/users/:username enforces authorization", func(t *testing.T) {
		body := `{"display_name":"Hacked"}`
		// Unauthenticated
		req := httptest.NewRequest(http.MethodPatch, "/api/users/ahmed_cp", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("unauthenticated: got %d, want 401", rec.Code)
		}

		// Different user -> 403
		req = httptest.NewRequest(http.MethodPatch, "/api/users/ahmed_cp", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Username", "other_user")
		req.Header.Set("X-User-Role", "User")
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("different user: got %d, want 403", rec.Code)
		}
	})

	t.Run("PATCH /api/users/:username updates username, display_name, bio, country_code", func(t *testing.T) {
		body := `{"username":"ahmed_updated","display_name":"Ahmed H.","bio":"I love algorithms","country_code":"eg"}`
		req := httptest.NewRequest(http.MethodPatch, "/api/users/ahmed_cp", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Username", "ahmed_cp")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want 200 (body=%s)", rec.Code, rec.Body.String())
		}
		var got model.UserProfileResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal error: %v", err)
		}
		if got.User.Username != "ahmed_updated" {
			t.Fatalf("got username %q, want ahmed_updated", got.User.Username)
		}
		if got.User.DisplayName == nil || *got.User.DisplayName != "Ahmed H." {
			t.Fatalf("unexpected display_name: %v", got.User.DisplayName)
		}
		if got.User.Bio == nil || *got.User.Bio != "I love algorithms" {
			t.Fatalf("unexpected bio: %v", got.User.Bio)
		}
		if got.User.CountryCode == nil || *got.User.CountryCode != "EG" {
			t.Fatalf("expected normalized country_code EG, got %v", got.User.CountryCode)
		}
	})
}

func TestProfileHandler_ValidationRejectsInvalidData(t *testing.T) {
	store := newFakeProfileStore()
	r := setupProfileTestRouter(store)

	cases := []struct {
		name string
		body string
	}{
		{"empty json object", `{}`},
		{"malformed json", `{bad`},
		{"username too short", `{"username":"ab"}`},
		{"username invalid chars", `{"username":"bad user!"}`},
		{"display_name whitespace", `{"display_name":"   "}`},
		{"display_name too long", `{"display_name":"` + strings.Repeat("a", 101) + `"}`},
		{"bio too long", `{"bio":"` + strings.Repeat("b", 1001) + `"}`},
		{"invalid email", `{"email":"not-an-email"}`},
		{"invalid avatar url", `{"avatar_url":"ftp://example.com/a.png"}`},
		{"invalid country code", `{"country_code":"E"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPatch, "/api/users/ahmed_cp", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Username", "ahmed_cp")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: got %d, want 400 (body=%s)", tc.name, rec.Code, rec.Body.String())
			}
			var errEnv response.ErrorEnvelope
			if err := json.Unmarshal(rec.Body.Bytes(), &errEnv); err != nil {
				t.Fatalf("%s: expected JSON error envelope: %v", tc.name, err)
			}
			if errEnv.Error.Code == "" {
				t.Fatalf("%s: expected non-empty error code", tc.name)
			}
		})
	}
}

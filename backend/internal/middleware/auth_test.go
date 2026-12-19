package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/auth"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

type stubUserLookup struct {
	users map[int64]*model.AuthUser
}

func (s *stubUserLookup) GetAuthUserByID(_ context.Context, userID int64) (*model.AuthUser, error) {
	u, ok := s.users[userID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return u, nil
}

func TestAuthenticateRetrievesRoleFromDatabase(t *testing.T) {
	tokens := auth.NewTokenManager("test-secret", time.Hour)
	lookup := &stubUserLookup{
		users: map[int64]*model.AuthUser{
			10: {
				UserID:   10,
				Username: "alice",
				Role:     "Admin",
				IsActive: true,
			},
		},
	}

	tok, err := tokens.GenerateToken(10, "alice", "User") // stale JWT role
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}

	var gotUser *model.AuthUser
	h := Chain(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := UserFromContext(r.Context())
			if !ok {
				t.Fatal("expected user in context")
			}
			gotUser = u
			w.WriteHeader(http.StatusOK)
		}),
		Authenticate(tokens, lookup),
	)

	req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	if gotUser == nil || gotUser.Role != "Admin" {
		t.Fatalf("expected DB role Admin, got %+v", gotUser)
	}
}

func TestAuthenticateRejectsInactiveAndMissingUsersWith401(t *testing.T) {
	tokens := auth.NewTokenManager("test-secret", time.Hour)
	lookup := &stubUserLookup{
		users: map[int64]*model.AuthUser{
			1: {UserID: 1, Username: "inactive", Role: "User", IsActive: false},
		},
	}

	h := Chain(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
		Authenticate(tokens, lookup),
	)

	// Inactive user -> 401
	tokInactive, _ := tokens.GenerateToken(1, "inactive", "User")
	req1 := httptest.NewRequest(http.MethodGet, "/api/protected", nil)
	req1.Header.Set("Authorization", "Bearer "+tokInactive)
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusUnauthorized {
		t.Fatalf("inactive user: got status %d, want 401", rec1.Code)
	}

	// Nonexistent user -> 401
	tokMissing, _ := tokens.GenerateToken(999, "missing", "User")
	req2 := httptest.NewRequest(http.MethodGet, "/api/protected", nil)
	req2.Header.Set("Authorization", "Bearer "+tokMissing)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("missing user: got status %d, want 401", rec2.Code)
	}
}

func TestRequireAdminAuthorization(t *testing.T) {
	tokens := auth.NewTokenManager("test-secret", time.Hour)
	lookup := &stubUserLookup{
		users: map[int64]*model.AuthUser{
			1: {UserID: 1, Username: "regular_user", Role: "User", IsActive: true},
			2: {UserID: 2, Username: "lower_user", Role: "user", IsActive: true},
			3: {UserID: 3, Username: "setter", Role: "Problem Setter", IsActive: true},
			4: {UserID: 4, Username: "admin_user", Role: "Admin", IsActive: true},
			5: {UserID: 5, Username: "admin_lower", Role: "admin", IsActive: true},
		},
	}

	protected := Chain(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			response.JSON(w, http.StatusOK, map[string]string{"ok": "true"})
		}),
		Authenticate(tokens, lookup),
		RequireAdmin(),
	)

	cases := []struct {
		name       string
		userID     int64
		withAuth   bool
		wantStatus int
	}{
		{name: "unauthenticated returns 401", withAuth: false, wantStatus: http.StatusUnauthorized},
		{name: "User role returns 403", userID: 1, withAuth: true, wantStatus: http.StatusForbidden},
		{name: "lowercase user role returns 403", userID: 2, withAuth: true, wantStatus: http.StatusForbidden},
		{name: "Problem Setter role returns 403", userID: 3, withAuth: true, wantStatus: http.StatusForbidden},
		{name: "Admin role returns 200", userID: 4, withAuth: true, wantStatus: http.StatusOK},
		{name: "lowercase admin role returns 200", userID: 5, withAuth: true, wantStatus: http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/admin/check", nil)
			if tc.withAuth {
				u := lookup.users[tc.userID]
				tok, err := tokens.GenerateToken(tc.userID, u.Username, u.Role)
				if err != nil {
					t.Fatalf("GenerateToken: %v", err)
				}
				req.Header.Set("Authorization", "Bearer "+tok)
			}
			rec := httptest.NewRecorder()
			protected.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d (body=%s)", rec.Code, tc.wantStatus, rec.Body.String())
			}

			if tc.wantStatus == http.StatusForbidden {
				var env response.ErrorEnvelope
				if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
					t.Fatalf("expected JSON error: %v", err)
				}
				if env.Error.Code != "forbidden" {
					t.Fatalf("got error code %q, want forbidden", env.Error.Code)
				}
			}
		})
	}
}

func TestRequireAdminStandaloneContextChecks(t *testing.T) {
	h := Chain(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
		RequireAdmin(),
	)

	// Missing user in context -> 401
	reqNoUser := httptest.NewRequest(http.MethodGet, "/api/admin/only", nil)
	recNoUser := httptest.NewRecorder()
	h.ServeHTTP(recNoUser, reqNoUser)
	if recNoUser.Code != http.StatusUnauthorized {
		t.Fatalf("no user in context: got status %d, want 401", recNoUser.Code)
	}

	// Mixed-case Admin with whitespace -> 200
	reqAdmin := httptest.NewRequest(http.MethodGet, "/api/admin/only", nil)
	reqAdmin = reqAdmin.WithContext(WithAuthenticatedUser(reqAdmin.Context(), &model.AuthUser{
		UserID:   9,
		Username: "root",
		Role:     "  aDmIn ",
		IsActive: true,
	}))
	recAdmin := httptest.NewRecorder()
	h.ServeHTTP(recAdmin, reqAdmin)
	if recAdmin.Code != http.StatusOK {
		t.Fatalf("mixed-case Admin: got status %d, want 200", recAdmin.Code)
	}
}

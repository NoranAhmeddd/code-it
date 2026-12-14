package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/service"
	"github.com/gin-gonic/gin"
)

type stubBookmarkStore struct {
	addUser string
	addID   string
	addResp *model.BookmarkItem
	addErr  error

	remUser string
	remID   string
	remErr  error

	statusResp *model.BookmarkStatusResponse
	statusErr  error

	listUser string
	listResp *model.PaginatedBookmarksResponse
	listErr  error
}

func (s *stubBookmarkStore) AddBookmark(_ context.Context, username, idOrCode string) (*model.BookmarkItem, error) {
	s.addUser = username
	s.addID = idOrCode
	return s.addResp, s.addErr
}

func (s *stubBookmarkStore) RemoveBookmark(_ context.Context, username, idOrCode string) error {
	s.remUser = username
	s.remID = idOrCode
	return s.remErr
}

func (s *stubBookmarkStore) GetBookmarkStatus(_ context.Context, _, _ string) (*model.BookmarkStatusResponse, error) {
	return s.statusResp, s.statusErr
}

func (s *stubBookmarkStore) ListBookmarks(_ context.Context, username string, _, _ int) (*model.PaginatedBookmarksResponse, error) {
	s.listUser = username
	return s.listResp, s.listErr
}

func setupBookmarkTestRouter(coord BookmarkCoordinator) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	auth := middleware.RequireGinAuth()
	h := NewBookmarkHandler(coord)

	r.GET("/api/bookmarks", auth, h.GetMyBookmarks)
	r.POST("/api/bookmarks", auth, h.CreateBookmark)
	r.DELETE("/api/bookmarks/:id", auth, h.UnbookmarkProblem)
	r.GET("/api/problems/:id/bookmark", auth, h.GetProblemBookmarkStatus)
	r.POST("/api/problems/:id/bookmark", auth, h.BookmarkProblem)
	r.DELETE("/api/problems/:id/bookmark", auth, h.UnbookmarkProblem)
	r.GET("/api/users/:username/bookmarks", auth, h.GetUserBookmarks)
	return r
}

func TestBookmarkHandler(t *testing.T) {
	t.Run("requires authentication on all bookmark endpoints", func(t *testing.T) {
		svc := service.NewBookmarkService(&stubBookmarkStore{})
		r := setupBookmarkTestRouter(svc)

		reqs := []struct {
			method string
			path   string
		}{
			{http.MethodGet, "/api/bookmarks"},
			{http.MethodPost, "/api/bookmarks"},
			{http.MethodPost, "/api/problems/DEMO001/bookmark"},
			{http.MethodDelete, "/api/problems/DEMO001/bookmark"},
			{http.MethodGet, "/api/problems/DEMO001/bookmark"},
			{http.MethodGet, "/api/users/ahmed_cp/bookmarks"},
		}
		for _, tc := range reqs {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("%s %s: got status %d, want 401", tc.method, tc.path, rec.Code)
			}
		}
	})

	t.Run("bookmarks, lists, checks status, and removes bookmark for user", func(t *testing.T) {
		store := &stubBookmarkStore{
			addResp: &model.BookmarkItem{
				ProblemID:    1,
				ProblemCode:  "DEMO001",
				Title:        "Two Sum",
				Status:       "approved",
				Tags:         []string{"Math"},
				BookmarkedAt: "2026-12-14T00:00:00Z",
			},
			listResp: &model.PaginatedBookmarksResponse{
				Items:      []model.BookmarkItem{{ProblemID: 1, ProblemCode: "DEMO001", Title: "Two Sum"}},
				Pagination: model.PaginationMeta{Page: 1, Limit: 20, Total: 1, TotalPages: 1},
			},
			statusResp: &model.BookmarkStatusResponse{
				ProblemID:   1,
				ProblemCode: "DEMO001",
				Bookmarked:  true,
			},
		}
		svc := service.NewBookmarkService(store)
		r := setupBookmarkTestRouter(svc)

		// Add via POST /api/problems/:id/bookmark
		req := httptest.NewRequest(http.MethodPost, "/api/problems/DEMO001/bookmark", nil)
		req.Header.Set("X-Username", "ahmed_cp")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("add bookmark: got %d, want 201; body=%s", rec.Code, rec.Body.String())
		}
		if store.addUser != "ahmed_cp" || store.addID != "DEMO001" {
			t.Fatalf("unexpected add args: user=%q id=%q", store.addUser, store.addID)
		}

		// Add via POST /api/bookmarks with JSON body
		req = httptest.NewRequest(http.MethodPost, "/api/bookmarks", bytes.NewBufferString(`{"problem_id":1}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Username", "ahmed_cp")
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create bookmark: got %d, want 201; body=%s", rec.Code, rec.Body.String())
		}

		// List own bookmarks
		req = httptest.NewRequest(http.MethodGet, "/api/bookmarks", nil)
		req.Header.Set("X-Username", "ahmed_cp")
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("list bookmarks: got %d, want 200; body=%s", rec.Code, rec.Body.String())
		}
		var listBody model.PaginatedBookmarksResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &listBody); err != nil {
			t.Fatalf("decode list: %v", err)
		}
		if len(listBody.Items) != 1 || listBody.Items[0].ProblemCode != "DEMO001" {
			t.Fatalf("unexpected list items: %+v", listBody)
		}

		// Check bookmark status
		req = httptest.NewRequest(http.MethodGet, "/api/problems/DEMO001/bookmark", nil)
		req.Header.Set("X-Username", "ahmed_cp")
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status: got %d, want 200", rec.Code)
		}

		// Remove bookmark
		req = httptest.NewRequest(http.MethodDelete, "/api/problems/DEMO001/bookmark", nil)
		req.Header.Set("X-Username", "ahmed_cp")
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("delete: got %d, want 200; body=%s", rec.Code, rec.Body.String())
		}
		if store.remUser != "ahmed_cp" || store.remID != "DEMO001" {
			t.Fatalf("unexpected remove args: user=%q id=%q", store.remUser, store.remID)
		}
	})

	t.Run("forbids viewing another user's bookmarks and returns 404 when removing missing bookmark", func(t *testing.T) {
		store := &stubBookmarkStore{remErr: repository.ErrNotFound}
		svc := service.NewBookmarkService(store)
		r := setupBookmarkTestRouter(svc)

		req := httptest.NewRequest(http.MethodGet, "/api/users/omar_dev/bookmarks", nil)
		req.Header.Set("X-Username", "ahmed_cp")
		req.Header.Set("X-User-Role", "User")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("got %d, want 403", rec.Code)
		}

		req = httptest.NewRequest(http.MethodDelete, "/api/bookmarks/DEMO001", nil)
		req.Header.Set("X-Username", "ahmed_cp")
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("got %d, want 404", rec.Code)
		}
	})
}

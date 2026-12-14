package service

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

type fakeBookmarkStore struct {
	addUser string
	addID   string
	addResp *model.BookmarkItem
	addErr  error

	remUser string
	remID   string
	remErr  error

	statusResp *model.BookmarkStatusResponse
	statusErr  error

	listUser  string
	listPage  int
	listLimit int
	listResp  *model.PaginatedBookmarksResponse
	listErr   error
}

func (f *fakeBookmarkStore) AddBookmark(_ context.Context, username, idOrCode string) (*model.BookmarkItem, error) {
	f.addUser = username
	f.addID = idOrCode
	return f.addResp, f.addErr
}

func (f *fakeBookmarkStore) RemoveBookmark(_ context.Context, username, idOrCode string) error {
	f.remUser = username
	f.remID = idOrCode
	return f.remErr
}

func (f *fakeBookmarkStore) GetBookmarkStatus(_ context.Context, _, _ string) (*model.BookmarkStatusResponse, error) {
	return f.statusResp, f.statusErr
}

func (f *fakeBookmarkStore) ListBookmarks(_ context.Context, username string, page, limit int) (*model.PaginatedBookmarksResponse, error) {
	f.listUser = username
	f.listPage = page
	f.listLimit = limit
	return f.listResp, f.listErr
}

func TestBookmarkServiceOperations(t *testing.T) {
	ctx := context.Background()

	t.Run("requires authentication for bookmark operations", func(t *testing.T) {
		svc := NewBookmarkService(&fakeBookmarkStore{})

		if _, err := svc.AddBookmark(ctx, "", "DEMO001"); err == nil {
			t.Fatal("expected error for empty user")
		} else {
			var appErr *response.AppError
			if !errors.As(err, &appErr) || appErr.Status != http.StatusUnauthorized {
				t.Fatalf("expected 401 AppError, got %v", err)
			}
		}

		if err := svc.RemoveBookmark(ctx, "", "DEMO001"); err == nil {
			t.Fatal("expected error for empty user")
		}
		if _, err := svc.ListMyBookmarks(ctx, "", 1, 20); err == nil {
			t.Fatal("expected error for empty user")
		}
	})

	t.Run("enforces user-specific authorization on ListUserBookmarks", func(t *testing.T) {
		store := &fakeBookmarkStore{
			listResp: &model.PaginatedBookmarksResponse{Items: []model.BookmarkItem{}},
		}
		svc := NewBookmarkService(store)

		_, err := svc.ListUserBookmarks(ctx, "ahmed_cp", "User", "omar_dev", 1, 20)
		var appErr *response.AppError
		if !errors.As(err, &appErr) || appErr.Status != http.StatusForbidden {
			t.Fatalf("expected 403 AppError for non-owner, got %v", err)
		}

		// Owner succeeds
		if _, err := svc.ListUserBookmarks(ctx, "ahmed_cp", "User", "AHMED_CP", 1, 20); err != nil {
			t.Fatalf("expected owner to succeed, got %v", err)
		}

		// Admin succeeds
		if _, err := svc.ListUserBookmarks(ctx, "admin_demo", "Admin", "omar_dev", 2, 200); err != nil {
			t.Fatalf("expected admin to succeed, got %v", err)
		}
		if store.listPage != 2 || store.listLimit != 100 {
			t.Fatalf("expected normalized pagination 2/100, got %d/%d", store.listPage, store.listLimit)
		}
	})

	t.Run("propagates nil db", func(t *testing.T) {
		svc := NewBookmarkService(nil)
		if _, err := svc.AddBookmark(ctx, "ahmed_cp", "DEMO001"); !errors.Is(err, repository.ErrNilDB) {
			t.Fatalf("expected ErrNilDB, got %v", err)
		}
	})
}

package service

import (
	"context"
	"net/http"
	"strings"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

// BookmarkStore abstracts persistence for user-specific problem bookmarks.
type BookmarkStore interface {
	AddBookmark(ctx context.Context, username, idOrCode string) (*model.BookmarkItem, error)
	RemoveBookmark(ctx context.Context, username, idOrCode string) error
	GetBookmarkStatus(ctx context.Context, username, idOrCode string) (*model.BookmarkStatusResponse, error)
	ListBookmarks(ctx context.Context, username string, page, limit int) (*model.PaginatedBookmarksResponse, error)
}

// BookmarkService enforces user authorization and coordinates bookmark operations.
type BookmarkService struct {
	store BookmarkStore
}

func NewBookmarkService(store BookmarkStore) *BookmarkService {
	return &BookmarkService{store: store}
}

// AddBookmark bookmarks a problem for the authenticated user.
func (s *BookmarkService) AddBookmark(ctx context.Context, username, idOrCode string) (*model.BookmarkItem, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	user := strings.TrimSpace(username)
	if user == "" {
		return nil, response.NewAppError(http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
	}
	id := strings.TrimSpace(idOrCode)
	if id == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "invalid_request", "Problem identifier is required", nil)
	}
	return s.store.AddBookmark(ctx, user, id)
}

// RemoveBookmark removes a bookmarked problem for the authenticated user.
func (s *BookmarkService) RemoveBookmark(ctx context.Context, username, idOrCode string) error {
	if s == nil || s.store == nil {
		return repository.ErrNilDB
	}
	user := strings.TrimSpace(username)
	if user == "" {
		return response.NewAppError(http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
	}
	id := strings.TrimSpace(idOrCode)
	if id == "" {
		return response.NewAppError(http.StatusBadRequest, "invalid_request", "Problem identifier is required", nil)
	}
	return s.store.RemoveBookmark(ctx, user, id)
}

// GetBookmarkStatus checks whether the authenticated user has bookmarked a problem.
func (s *BookmarkService) GetBookmarkStatus(ctx context.Context, username, idOrCode string) (*model.BookmarkStatusResponse, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	user := strings.TrimSpace(username)
	if user == "" {
		return nil, response.NewAppError(http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
	}
	id := strings.TrimSpace(idOrCode)
	if id == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "invalid_request", "Problem identifier is required", nil)
	}
	return s.store.GetBookmarkStatus(ctx, user, id)
}

// ListMyBookmarks returns paginated bookmarks for the authenticated user.
func (s *BookmarkService) ListMyBookmarks(ctx context.Context, username string, page, limit int) (*model.PaginatedBookmarksResponse, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	user := strings.TrimSpace(username)
	if user == "" {
		return nil, response.NewAppError(http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
	}
	page, limit = normalizePagination(page, limit)
	return s.store.ListBookmarks(ctx, user, page, limit)
}

// ListUserBookmarks returns paginated bookmarks for targetUsername if caller is that user or an Admin.
func (s *BookmarkService) ListUserBookmarks(ctx context.Context, viewerUsername, viewerRole, targetUsername string, page, limit int) (*model.PaginatedBookmarksResponse, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	viewer := strings.TrimSpace(viewerUsername)
	if viewer == "" {
		return nil, response.NewAppError(http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
	}
	target := strings.TrimSpace(targetUsername)
	if target == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "invalid_request", "Username is required", nil)
	}
	if !strings.EqualFold(viewer, target) && !IsAdminRole(viewerRole) {
		return nil, response.NewAppError(http.StatusForbidden, "forbidden", "You are not authorized to view another user's bookmarks", nil)
	}
	page, limit = normalizePagination(page, limit)
	return s.store.ListBookmarks(ctx, target, page, limit)
}

func normalizePagination(page, limit int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return page, limit
}

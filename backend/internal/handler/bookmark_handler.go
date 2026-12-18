package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/gin-gonic/gin"
)

// BookmarkCoordinator abstracts bookmark operations for BookmarkHandler.
type BookmarkCoordinator interface {
	AddBookmark(ctx context.Context, username, idOrCode string) (*model.BookmarkItem, error)
	RemoveBookmark(ctx context.Context, username, idOrCode string) error
	GetBookmarkStatus(ctx context.Context, username, idOrCode string) (*model.BookmarkStatusResponse, error)
	ListMyBookmarks(ctx context.Context, username string, page, limit int) (*model.PaginatedBookmarksResponse, error)
	ListUserBookmarks(ctx context.Context, viewerUsername, viewerRole, targetUsername string, page, limit int) (*model.PaginatedBookmarksResponse, error)
}

// BookmarkHandler handles user-specific problem bookmark endpoints using Gin.
type BookmarkHandler struct {
	bookmarks BookmarkCoordinator
}

func NewBookmarkHandler(bookmarks BookmarkCoordinator) *BookmarkHandler {
	return &BookmarkHandler{bookmarks: bookmarks}
}

// BookmarkProblem bookmarks the problem specified by :id for the authenticated user.
func (h *BookmarkHandler) BookmarkProblem(c *gin.Context) {
	username := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if username == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}

	idOrCode := strings.TrimSpace(c.Param("id"))
	if idOrCode == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Problem identifier is required")
		return
	}

	if h.bookmarks == nil {
		handleGinRepoError(c, "bookmark problem", "Problem or user not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	item, err := h.bookmarks.AddBookmark(ctx, username, idOrCode)
	if err != nil {
		handleGinRepoError(c, "bookmark problem", "Problem or user not found", err)
		return
	}

	c.JSON(http.StatusCreated, item)
}

// CreateBookmark bookmarks a problem specified by problem_id or problem_code in the JSON body.
func (h *BookmarkHandler) CreateBookmark(c *gin.Context) {
	username := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if username == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}

	var req model.CreateBookmarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginError(c, http.StatusBadRequest, "invalid_request", "Invalid JSON request body")
		return
	}

	idOrCode := strings.TrimSpace(req.ProblemCode)
	if idOrCode == "" && req.ProblemID != nil {
		if *req.ProblemID < 1 {
			ginError(c, http.StatusBadRequest, "validation_error", "problem_id must be a positive integer")
			return
		}
		idOrCode = strconv.FormatInt(*req.ProblemID, 10)
	}
	if idOrCode == "" {
		ginError(c, http.StatusBadRequest, "validation_error", "problem_id or problem_code is required")
		return
	}

	if h.bookmarks == nil {
		handleGinRepoError(c, "bookmark problem", "Problem or user not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	item, err := h.bookmarks.AddBookmark(ctx, username, idOrCode)
	if err != nil {
		handleGinRepoError(c, "bookmark problem", "Problem or user not found", err)
		return
	}

	c.JSON(http.StatusCreated, item)
}

// UnbookmarkProblem removes the authenticated user's bookmark for :id.
func (h *BookmarkHandler) UnbookmarkProblem(c *gin.Context) {
	username := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if username == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}

	idOrCode := strings.TrimSpace(c.Param("id"))
	if idOrCode == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Problem identifier is required")
		return
	}

	if h.bookmarks == nil {
		handleGinRepoError(c, "remove bookmark", "Bookmark not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if err := h.bookmarks.RemoveBookmark(ctx, username, idOrCode); err != nil {
		handleGinRepoError(c, "remove bookmark", "Bookmark not found", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Bookmark removed",
		"problem": idOrCode,
	})
}

// GetProblemBookmarkStatus checks whether the authenticated user has bookmarked :id.
func (h *BookmarkHandler) GetProblemBookmarkStatus(c *gin.Context) {
	username := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if username == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}

	idOrCode := strings.TrimSpace(c.Param("id"))
	if idOrCode == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Problem identifier is required")
		return
	}

	if h.bookmarks == nil {
		handleGinRepoError(c, "retrieve bookmark status", "Problem or user not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	status, err := h.bookmarks.GetBookmarkStatus(ctx, username, idOrCode)
	if err != nil {
		handleGinRepoError(c, "retrieve bookmark status", "Problem or user not found", err)
		return
	}

	c.JSON(http.StatusOK, status)
}

// GetMyBookmarks returns the authenticated user's bookmarked problems.
func (h *BookmarkHandler) GetMyBookmarks(c *gin.Context) {
	username := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if username == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}

	page, limit, ok := parseBookmarkPagination(c)
	if !ok {
		return
	}

	if h.bookmarks == nil {
		handleGinRepoError(c, "retrieve bookmarks", "User not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	res, err := h.bookmarks.ListMyBookmarks(ctx, username, page, limit)
	if err != nil {
		handleGinRepoError(c, "retrieve bookmarks", "User not found", err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetUserBookmarks returns a user's bookmarked problems (authorized for the owner or Admin).
func (h *BookmarkHandler) GetUserBookmarks(c *gin.Context) {
	viewer := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if viewer == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	role := strings.TrimSpace(c.GetString(middleware.ContextRoleKey))

	target := strings.TrimSpace(c.Param("username"))
	if target == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Username is required")
		return
	}

	page, limit, ok := parseBookmarkPagination(c)
	if !ok {
		return
	}

	if h.bookmarks == nil {
		handleGinRepoError(c, "retrieve bookmarks", "User not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	res, err := h.bookmarks.ListUserBookmarks(ctx, viewer, role, target, page, limit)
	if err != nil {
		handleGinRepoError(c, "retrieve bookmarks", "User not found", err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func parseBookmarkPagination(c *gin.Context) (int, int, bool) {
	page := 1
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			ginError(c, http.StatusBadRequest, "invalid_query", `parameter "page" must be a positive integer`)
			return 0, 0, false
		}
		page = v
	}

	limit := 20
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			ginError(c, http.StatusBadRequest, "invalid_query", `parameter "limit" must be a positive integer`)
			return 0, 0, false
		}
		limit = v
		if limit > 100 {
			limit = 100
		}
	}

	return page, limit, true
}

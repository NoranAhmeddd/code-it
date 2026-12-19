package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

var validBlogCategories = map[string]string{
	"editorials":    "Editorials",
	"announcements": "Announcements",
	"tutorials":     "Tutorials",
	"platform":      "Platform",
	"community":     "Community",
}

var validBlogStatuses = map[string]bool{
	"pending":  true,
	"approved": true,
	"rejected": true,
}

// BlogStore defines the database operations needed by BlogHandler.
type BlogStore interface {
	ListBlogs(ctx context.Context, params model.BlogQueryParams) (*model.PaginatedBlogsResponse, error)
	GetBlogByID(ctx context.Context, blogID int64) (*model.Blog, error)
	CreateBlog(ctx context.Context, authorID int64, isAdmin bool, req model.CreateBlogRequest) (*model.Blog, error)
	UpdateBlog(ctx context.Context, blogID, actorUserID int64, isAdmin bool, req model.UpdateBlogRequest) (*model.Blog, error)
	UpdateBlogStatus(ctx context.Context, blogID int64, status string) error
	DeleteBlog(ctx context.Context, blogID, actorUserID int64, isAdmin bool) error
	ListBlogComments(ctx context.Context, blogID int64, page, limit int) (*model.PaginatedCommentsResponse, error)
	AddComment(ctx context.Context, blogID, userID int64, content string) (*model.BlogComment, error)
	DeleteComment(ctx context.Context, blogID, commentID, actorUserID int64, isAdmin bool) error
	GetEditorialByProblem(ctx context.Context, problemIDOrCode string, includeUnpublished bool) (*model.ProblemEditorial, error)
	UpsertEditorial(ctx context.Context, problemIDOrCode string, authorID int64, req model.UpsertEditorialRequest) (*model.ProblemEditorial, error)
	DeleteEditorial(ctx context.Context, problemIDOrCode string) error
}

type BlogLikeStore interface {
	IsBlogLikedByUser(ctx context.Context, blogID, userID int64) (bool, error)
	GetLikedCommentIDs(ctx context.Context, blogID, userID int64) (map[int64]bool, error)
	ToggleBlogLike(ctx context.Context, blogID, userID int64) (*model.BlogLikeResponse, error)
	ToggleCommentLike(ctx context.Context, blogID, commentID, userID int64) (*model.CommentLikeResponse, error)
}

type BlogHandler struct {
	store BlogStore
}

func NewBlogHandler(repo *repository.BlogRepository) *BlogHandler {
	return &BlogHandler{store: repo}
}

func NewBlogHandlerWithStore(store BlogStore) *BlogHandler {
	return &BlogHandler{store: store}
}

func normalizeBlogCategory(raw string) (string, bool) {
	canonical, ok := validBlogCategories[strings.ToLower(strings.TrimSpace(raw))]
	return canonical, ok
}

func handleBlogRepoError(w http.ResponseWriter, action, notFoundMsg string, err error) {
	if errors.Is(err, repository.ErrForbidden) {
		response.Error(w, http.StatusForbidden, "forbidden", "You do not have permission to modify this resource")
		return
	}
	handleRepoError(w, action, notFoundMsg, err)
}

func parsePositiveID(raw string) (int64, bool) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	return id, err == nil && id > 0
}

// ListBlogs returns paginated blogs. Non-admin users only see approved blogs.
func (h *BlogHandler) ListBlogs(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		handleRepoError(w, "list blogs", "Blog not found", repository.ErrNilDB)
		return
	}

	q := r.URL.Query()
	page, err := parsePositiveIntParam(q, []string{"page"}, 1)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_query", err.Error())
		return
	}
	limit, err := parsePositiveIntParam(q, []string{"limit", "page_size"}, 20)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_query", err.Error())
		return
	}
	if limit > 100 {
		limit = 100
	}

	category := strings.TrimSpace(q.Get("category"))
	if category != "" && !strings.EqualFold(category, "all") {
		canonical, ok := normalizeBlogCategory(category)
		if !ok {
			response.Error(w, http.StatusBadRequest, "invalid_query", "Invalid blog category")
			return
		}
		category = canonical
	}

	user, hasUser := middleware.UserFromContext(r.Context())
	isAdmin := hasUser && model.IsAdmin(user.Role)

	status := strings.ToLower(strings.TrimSpace(q.Get("status")))
	if !isAdmin {
		status = "approved"
	} else if status != "" && !validBlogStatuses[status] {
		response.Error(w, http.StatusBadRequest, "invalid_query", "Invalid blog status")
		return
	}

	var viewerUserID int64
	if hasUser {
		viewerUserID = user.UserID
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.store.ListBlogs(ctx, model.BlogQueryParams{
		Page:         page,
		Limit:        limit,
		Category:     category,
		Status:       status,
		Search:       strings.TrimSpace(q.Get("search")),
		Author:       strings.TrimSpace(q.Get("author")),
		ViewerUserID: viewerUserID,
	})
	if err != nil {
		handleBlogRepoError(w, "list blogs", "Blog not found", err)
		return
	}

	response.JSON(w, http.StatusOK, resp)
}

// GetBlog retrieves a single blog post. Unapproved blogs are visible only to their author or Admin.
func (h *BlogHandler) GetBlog(w http.ResponseWriter, r *http.Request) {
	blogID, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Valid blog id is required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "retrieve blog", "Blog not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	blog, err := h.store.GetBlogByID(ctx, blogID)
	if err != nil {
		handleBlogRepoError(w, "retrieve blog", "Blog not found", err)
		return
	}

	user, hasUser := middleware.UserFromContext(r.Context())
	if !strings.EqualFold(blog.Status, "approved") {
		if !hasUser || (!model.IsAdmin(user.Role) && user.UserID != blog.AuthorID) {
			response.Error(w, http.StatusNotFound, "not_found", "Blog not found")
			return
		}
	}

	if hasUser {
		if likeStore, ok := h.store.(BlogLikeStore); ok {
			if liked, lerr := likeStore.IsBlogLikedByUser(ctx, blog.BlogID, user.UserID); lerr == nil {
				blog.LikedByMe = liked
			}
			if likedComments, cerr := likeStore.GetLikedCommentIDs(ctx, blog.BlogID, user.UserID); cerr == nil {
				for i := range blog.Comments {
					blog.Comments[i].LikedByMe = likedComments[blog.Comments[i].CommentID]
				}
			}
		}
	}

	response.JSON(w, http.StatusOK, blog)
}

// CreateBlog creates a new blog post authored by the authenticated user.
func (h *BlogHandler) CreateBlog(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "create blog", "Blog not found", repository.ErrNilDB)
		return
	}

	var req model.CreateBlogRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "Invalid blog payload")
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)
	req.Summary = strings.TrimSpace(req.Summary)

	if len(req.Title) < 3 || len(req.Title) > 255 {
		response.Error(w, http.StatusBadRequest, "validation_error", "title must be between 3 and 255 characters")
		return
	}
	if len(req.Content) < 10 {
		response.Error(w, http.StatusBadRequest, "validation_error", "content must be at least 10 characters")
		return
	}
	canonicalCat, ok := normalizeBlogCategory(req.Category)
	if !ok {
		response.Error(w, http.StatusBadRequest, "validation_error", "category must be one of: Editorials, Announcements, Tutorials, Platform, Community")
		return
	}
	req.Category = canonicalCat

	isAdmin := model.IsAdmin(user.Role)
	if req.Status != "" {
		st := strings.ToLower(strings.TrimSpace(req.Status))
		if !isAdmin {
			response.Error(w, http.StatusForbidden, "forbidden", "Only admins can set blog status")
			return
		}
		if !validBlogStatuses[st] {
			response.Error(w, http.StatusBadRequest, "validation_error", "status must be pending, approved, or rejected")
			return
		}
		req.Status = st
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	created, err := h.store.CreateBlog(ctx, user.UserID, isAdmin, req)
	if err != nil {
		handleBlogRepoError(w, "create blog", "Blog not found", err)
		return
	}

	response.JSON(w, http.StatusCreated, created)
}

// UpdateBlog updates a blog post owned by the caller (or any blog if Admin).
func (h *BlogHandler) UpdateBlog(w http.ResponseWriter, r *http.Request) {
	blogID, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Valid blog id is required")
		return
	}
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "update blog", "Blog not found", repository.ErrNilDB)
		return
	}

	var req model.UpdateBlogRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "Invalid blog update payload")
		return
	}
	req.HasTags = req.Tags != nil

	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if len(t) < 3 || len(t) > 255 {
			response.Error(w, http.StatusBadRequest, "validation_error", "title must be between 3 and 255 characters")
			return
		}
		req.Title = &t
	}
	if req.Content != nil {
		c := strings.TrimSpace(*req.Content)
		if len(c) < 10 {
			response.Error(w, http.StatusBadRequest, "validation_error", "content must be at least 10 characters")
			return
		}
		req.Content = &c
	}
	if req.Category != nil {
		canonicalCat, ok := normalizeBlogCategory(*req.Category)
		if !ok {
			response.Error(w, http.StatusBadRequest, "validation_error", "category must be one of: Editorials, Announcements, Tutorials, Platform, Community")
			return
		}
		req.Category = &canonicalCat
	}

	isAdmin := model.IsAdmin(user.Role)
	if req.Status != nil {
		if !isAdmin {
			response.Error(w, http.StatusForbidden, "forbidden", "Only admins can update blog status")
			return
		}
		st := strings.ToLower(strings.TrimSpace(*req.Status))
		if !validBlogStatuses[st] {
			response.Error(w, http.StatusBadRequest, "validation_error", "status must be pending, approved, or rejected")
			return
		}
		req.Status = &st
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	updated, err := h.store.UpdateBlog(ctx, blogID, user.UserID, isAdmin, req)
	if err != nil {
		handleBlogRepoError(w, "update blog", "Blog not found", err)
		return
	}

	response.JSON(w, http.StatusOK, updated)
}

// UpdateBlogStatus approves or rejects a blog post (Admin only).
func (h *BlogHandler) UpdateBlogStatus(w http.ResponseWriter, r *http.Request) {
	blogID, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Valid blog id is required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "update blog status", "Blog not found", repository.ErrNilDB)
		return
	}

	var req model.UpdateStatusRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "Invalid status payload")
		return
	}
	st := strings.ToLower(strings.TrimSpace(req.Status))
	if !validBlogStatuses[st] {
		response.Error(w, http.StatusBadRequest, "validation_error", "status must be pending, approved, or rejected")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := h.store.UpdateBlogStatus(ctx, blogID, st); err != nil {
		handleBlogRepoError(w, "update blog status", "Blog not found", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"success": true,
		"blog_id": blogID,
		"status":  st,
	})
}

// DeleteBlog deletes a blog post owned by the caller (or any blog if Admin).
func (h *BlogHandler) DeleteBlog(w http.ResponseWriter, r *http.Request) {
	blogID, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Valid blog id is required")
		return
	}
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "delete blog", "Blog not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := h.store.DeleteBlog(ctx, blogID, user.UserID, model.IsAdmin(user.Role)); err != nil {
		handleBlogRepoError(w, "delete blog", "Blog not found", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"success": true,
		"blog_id": blogID,
	})
}

// ListComments returns paginated comments for a blog post.
func (h *BlogHandler) ListComments(w http.ResponseWriter, r *http.Request) {
	blogID, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Valid blog id is required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "list comments", "Blog not found", repository.ErrNilDB)
		return
	}

	q := r.URL.Query()
	page, err := parsePositiveIntParam(q, []string{"page"}, 1)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_query", err.Error())
		return
	}
	limit, err := parsePositiveIntParam(q, []string{"limit", "page_size"}, 20)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_query", err.Error())
		return
	}
	if limit > 100 {
		limit = 100
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.store.ListBlogComments(ctx, blogID, page, limit)
	if err != nil {
		handleBlogRepoError(w, "list comments", "Blog not found", err)
		return
	}

	if user, hasUser := middleware.UserFromContext(r.Context()); hasUser {
		if likeStore, ok := h.store.(BlogLikeStore); ok {
			if likedComments, cerr := likeStore.GetLikedCommentIDs(ctx, blogID, user.UserID); cerr == nil {
				for i := range resp.Items {
					resp.Items[i].LikedByMe = likedComments[resp.Items[i].CommentID]
				}
			}
		}
	}

	response.JSON(w, http.StatusOK, resp)
}

// ToggleBlogLike toggles the authenticated user's like on a blog post.
func (h *BlogHandler) ToggleBlogLike(w http.ResponseWriter, r *http.Request) {
	blogID, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Valid blog id is required")
		return
	}
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	likeStore, ok := h.store.(BlogLikeStore)
	if !ok {
		handleRepoError(w, "toggle blog like", "Blog not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	res, err := likeStore.ToggleBlogLike(ctx, blogID, user.UserID)
	if err != nil {
		handleBlogRepoError(w, "toggle blog like", "Blog not found", err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// ToggleCommentLike toggles the authenticated user's like on a blog comment.
func (h *BlogHandler) ToggleCommentLike(w http.ResponseWriter, r *http.Request) {
	blogID, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Valid blog id is required")
		return
	}
	commentID, ok := parsePositiveID(r.PathValue("commentId"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Valid comment id is required")
		return
	}
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	likeStore, ok := h.store.(BlogLikeStore)
	if !ok {
		handleRepoError(w, "toggle comment like", "Comment not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	res, err := likeStore.ToggleCommentLike(ctx, blogID, commentID, user.UserID)
	if err != nil {
		handleBlogRepoError(w, "toggle comment like", "Comment not found", err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// CreateComment adds a comment to a blog post for the authenticated user.
func (h *BlogHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	blogID, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Valid blog id is required")
		return
	}
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "create comment", "Blog not found", repository.ErrNilDB)
		return
	}

	var req model.CreateCommentRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "Invalid comment payload")
		return
	}
	content := strings.TrimSpace(req.Content)
	if content == "" || len(content) > 5000 {
		response.Error(w, http.StatusBadRequest, "validation_error", "content must be between 1 and 5000 characters")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	comment, err := h.store.AddComment(ctx, blogID, user.UserID, content)
	if err != nil {
		handleBlogRepoError(w, "create comment", "Blog not found", err)
		return
	}

	response.JSON(w, http.StatusCreated, comment)
}

// DeleteComment removes a comment owned by the caller (or any comment if Admin).
func (h *BlogHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	blogID, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Valid blog id is required")
		return
	}
	commentID, ok := parsePositiveID(r.PathValue("commentId"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Valid comment id is required")
		return
	}
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "delete comment", "Comment not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := h.store.DeleteComment(ctx, blogID, commentID, user.UserID, model.IsAdmin(user.Role)); err != nil {
		handleBlogRepoError(w, "delete comment", "Comment not found", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"success":    true,
		"blog_id":    blogID,
		"comment_id": commentID,
	})
}

// GetProblemEditorial retrieves the editorial for an existing problem.
func (h *BlogHandler) GetProblemEditorial(w http.ResponseWriter, r *http.Request) {
	idOrCode := strings.TrimSpace(r.PathValue("id"))
	if idOrCode == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Problem identifier is required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "retrieve editorial", "Editorial not found", repository.ErrNilDB)
		return
	}

	user, hasUser := middleware.UserFromContext(r.Context())
	includeUnpublished := hasUser && model.IsAdmin(user.Role)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	editorial, err := h.store.GetEditorialByProblem(ctx, idOrCode, includeUnpublished)
	if err != nil {
		handleBlogRepoError(w, "retrieve editorial", "Editorial not found", err)
		return
	}

	response.JSON(w, http.StatusOK, editorial)
}

// UpsertProblemEditorial creates or updates the editorial for an existing problem (Admin only).
func (h *BlogHandler) UpsertProblemEditorial(w http.ResponseWriter, r *http.Request) {
	idOrCode := strings.TrimSpace(r.PathValue("id"))
	if idOrCode == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Problem identifier is required")
		return
	}
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "save editorial", "Problem not found", repository.ErrNilDB)
		return
	}

	var req model.UpsertEditorialRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "Invalid editorial payload")
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)
	if len(req.Title) < 3 || len(req.Title) > 255 {
		response.Error(w, http.StatusBadRequest, "validation_error", "title must be between 3 and 255 characters")
		return
	}
	if len(req.Content) < 10 {
		response.Error(w, http.StatusBadRequest, "validation_error", "content must be at least 10 characters")
		return
	}
	if req.TimeComplexity != nil && len(strings.TrimSpace(*req.TimeComplexity)) > 120 {
		response.Error(w, http.StatusBadRequest, "validation_error", "time_complexity must not exceed 120 characters")
		return
	}
	if req.SpaceComplexity != nil && len(strings.TrimSpace(*req.SpaceComplexity)) > 120 {
		response.Error(w, http.StatusBadRequest, "validation_error", "space_complexity must not exceed 120 characters")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	editorial, err := h.store.UpsertEditorial(ctx, idOrCode, user.UserID, req)
	if err != nil {
		handleBlogRepoError(w, "save editorial", "Problem not found", err)
		return
	}

	status := http.StatusOK
	if r.Method == http.MethodPost {
		status = http.StatusCreated
	}
	response.JSON(w, status, editorial)
}

// DeleteProblemEditorial deletes the editorial for an existing problem (Admin only).
func (h *BlogHandler) DeleteProblemEditorial(w http.ResponseWriter, r *http.Request) {
	idOrCode := strings.TrimSpace(r.PathValue("id"))
	if idOrCode == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Problem identifier is required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "delete editorial", "Editorial not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := h.store.DeleteEditorial(ctx, idOrCode); err != nil {
		handleBlogRepoError(w, "delete editorial", "Editorial not found", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"success": true,
		"problem": idOrCode,
	})
}

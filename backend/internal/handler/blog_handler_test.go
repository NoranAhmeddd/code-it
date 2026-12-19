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
)

type fakeBlogStore struct {
	blogs     map[int64]*model.Blog
	comments  map[int64]*model.BlogComment
	editorial *model.ProblemEditorial
	nextID    int64
}

func newFakeBlogStore() *fakeBlogStore {
	return &fakeBlogStore{
		blogs: map[int64]*model.Blog{
			1: {
				BlogID:   1,
				AuthorID: 10,
				Author:   "alice",
				Title:    "Approved Tutorial",
				Category: "Tutorials",
				Content:  "Detailed explanation of binary search.",
				Status:   "approved",
				Tags:     []string{"binary-search"},
			},
			2: {
				BlogID:   2,
				AuthorID: 10,
				Author:   "alice",
				Title:    "Pending Draft",
				Category: "Community",
				Content:  "Work in progress blog content.",
				Status:   "pending",
				Tags:     []string{},
			},
		},
		comments: map[int64]*model.BlogComment{
			100: {
				CommentID: 100,
				BlogID:    1,
				UserID:    10,
				Author:    "alice",
				Content:   "Great post!",
			},
		},
		editorial: &model.ProblemEditorial{
			EditorialID:  1,
			ProblemID:    1,
			ProblemCode:  "DEMO001",
			ProblemTitle: "Two Sum",
			AuthorID:     1,
			Author:       "admin_demo",
			Title:        "Hash Map Solution",
			Content:      "Use a hash map for O(n) lookup.",
			IsPublished:  true,
		},
		nextID: 3,
	}
}

func (f *fakeBlogStore) ListBlogs(_ context.Context, params model.BlogQueryParams) (*model.PaginatedBlogsResponse, error) {
	items := make([]model.Blog, 0)
	for _, b := range f.blogs {
		if params.Status != "" && b.Status != params.Status {
			continue
		}
		items = append(items, *b)
	}
	return &model.PaginatedBlogsResponse{
		Items: items,
		Pagination: model.PaginationMeta{
			Page:       params.Page,
			Limit:      params.Limit,
			Total:      len(items),
			TotalPages: 1,
		},
	}, nil
}

func (f *fakeBlogStore) GetBlogByID(_ context.Context, blogID int64) (*model.Blog, error) {
	b, ok := f.blogs[blogID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return b, nil
}

func (f *fakeBlogStore) CreateBlog(_ context.Context, authorID int64, isAdmin bool, req model.CreateBlogRequest) (*model.Blog, error) {
	id := f.nextID
	f.nextID++
	st := "pending"
	if isAdmin && req.Status != "" {
		st = req.Status
	}
	b := &model.Blog{
		BlogID:   id,
		AuthorID: authorID,
		Title:    req.Title,
		Category: req.Category,
		Content:  req.Content,
		Status:   st,
		Tags:     req.Tags,
	}
	f.blogs[id] = b
	return b, nil
}

func (f *fakeBlogStore) UpdateBlog(_ context.Context, blogID, actorUserID int64, isAdmin bool, req model.UpdateBlogRequest) (*model.Blog, error) {
	b, ok := f.blogs[blogID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	if !isAdmin && b.AuthorID != actorUserID {
		return nil, repository.ErrForbidden
	}
	if req.Title != nil {
		b.Title = *req.Title
	}
	if req.Content != nil {
		b.Content = *req.Content
	}
	return b, nil
}

func (f *fakeBlogStore) UpdateBlogStatus(_ context.Context, blogID int64, status string) error {
	b, ok := f.blogs[blogID]
	if !ok {
		return repository.ErrNotFound
	}
	b.Status = status
	return nil
}

func (f *fakeBlogStore) DeleteBlog(_ context.Context, blogID, actorUserID int64, isAdmin bool) error {
	b, ok := f.blogs[blogID]
	if !ok {
		return repository.ErrNotFound
	}
	if !isAdmin && b.AuthorID != actorUserID {
		return repository.ErrForbidden
	}
	delete(f.blogs, blogID)
	return nil
}

func (f *fakeBlogStore) ListBlogComments(_ context.Context, blogID int64, page, limit int) (*model.PaginatedCommentsResponse, error) {
	if _, ok := f.blogs[blogID]; !ok {
		return nil, repository.ErrNotFound
	}
	items := make([]model.BlogComment, 0)
	for _, c := range f.comments {
		if c.BlogID == blogID {
			items = append(items, *c)
		}
	}
	return &model.PaginatedCommentsResponse{
		Items: items,
		Pagination: model.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      len(items),
			TotalPages: 1,
		},
	}, nil
}

func (f *fakeBlogStore) AddComment(_ context.Context, blogID, userID int64, content string) (*model.BlogComment, error) {
	if _, ok := f.blogs[blogID]; !ok {
		return nil, repository.ErrNotFound
	}
	c := &model.BlogComment{
		CommentID: 101,
		BlogID:    blogID,
		UserID:    userID,
		Content:   content,
	}
	f.comments[c.CommentID] = c
	return c, nil
}

func (f *fakeBlogStore) DeleteComment(_ context.Context, blogID, commentID, actorUserID int64, isAdmin bool) error {
	c, ok := f.comments[commentID]
	if !ok || c.BlogID != blogID {
		return repository.ErrNotFound
	}
	if !isAdmin && c.UserID != actorUserID {
		return repository.ErrForbidden
	}
	delete(f.comments, commentID)
	return nil
}

func (f *fakeBlogStore) GetEditorialByProblem(_ context.Context, idOrCode string, includeUnpublished bool) (*model.ProblemEditorial, error) {
	if f.editorial == nil || idOrCode != "DEMO001" {
		return nil, repository.ErrNotFound
	}
	if !includeUnpublished && !f.editorial.IsPublished {
		return nil, repository.ErrNotFound
	}
	return f.editorial, nil
}

func (f *fakeBlogStore) UpsertEditorial(_ context.Context, idOrCode string, authorID int64, req model.UpsertEditorialRequest) (*model.ProblemEditorial, error) {
	if idOrCode != "DEMO001" {
		return nil, repository.ErrNotFound
	}
	pub := true
	if req.IsPublished != nil {
		pub = *req.IsPublished
	}
	f.editorial = &model.ProblemEditorial{
		EditorialID: 1,
		ProblemID:   1,
		ProblemCode: "DEMO001",
		AuthorID:    authorID,
		Title:       req.Title,
		Content:     req.Content,
		IsPublished: pub,
	}
	return f.editorial, nil
}

func (f *fakeBlogStore) DeleteEditorial(_ context.Context, idOrCode string) error {
	if f.editorial == nil || idOrCode != "DEMO001" {
		return repository.ErrNotFound
	}
	f.editorial = nil
	return nil
}

func withUser(req *http.Request, userID int64, username, role string) *http.Request {
	return req.WithContext(middleware.WithAuthenticatedUser(req.Context(), &model.AuthUser{
		UserID:   userID,
		Username: username,
		Role:     role,
		IsActive: true,
	}))
}

func TestBlogCRUDAndOwnership(t *testing.T) {
	store := newFakeBlogStore()
	bh := NewBlogHandlerWithStore(store)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/blogs", bh.ListBlogs)
	mux.HandleFunc("GET /api/blogs/{id}", bh.GetBlog)
	mux.HandleFunc("POST /api/blogs", bh.CreateBlog)
	mux.HandleFunc("PUT /api/blogs/{id}", bh.UpdateBlog)
	mux.HandleFunc("DELETE /api/blogs/{id}", bh.DeleteBlog)
	mux.Handle("PATCH /api/blogs/{id}/status", middleware.RequireAdmin()(http.HandlerFunc(bh.UpdateBlogStatus)))

	// Public list only returns approved blogs
	listReq := httptest.NewRequest(http.MethodGet, "/api/blogs?status=pending", nil)
	listRec := httptest.NewRecorder()
	mux.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /api/blogs status=%d want 200", listRec.Code)
	}
	var listOut model.PaginatedBlogsResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &listOut); err != nil {
		t.Fatalf("decode list failed: %v", err)
	}
	if len(listOut.Items) != 1 || listOut.Items[0].BlogID != 1 {
		t.Fatalf("expected only approved blog 1, got %+v", listOut.Items)
	}

	// Non-author cannot view pending blog
	getPendingReq := withUser(httptest.NewRequest(http.MethodGet, "/api/blogs/2", nil), 99, "bob", model.RoleUser)
	getPendingRec := httptest.NewRecorder()
	mux.ServeHTTP(getPendingRec, getPendingReq)
	if getPendingRec.Code != http.StatusNotFound {
		t.Fatalf("non-author GET pending blog status=%d want 404", getPendingRec.Code)
	}

	// Create blog validates fields and creates pending post for User
	badCreateReq := withUser(httptest.NewRequest(http.MethodPost, "/api/blogs", bytes.NewBufferString(`{"title":"ab","category":"Tutorials","content":"too short"}`)), 10, "alice", model.RoleUser)
	badCreateRec := httptest.NewRecorder()
	mux.ServeHTTP(badCreateRec, badCreateReq)
	if badCreateRec.Code != http.StatusBadRequest {
		t.Fatalf("invalid create blog status=%d want 400", badCreateRec.Code)
	}

	createReq := withUser(httptest.NewRequest(http.MethodPost, "/api/blogs", bytes.NewBufferString(`{"title":"Segment Tree Guide","category":"Tutorials","content":"Complete segment tree tutorial with lazy propagation."}`)), 10, "alice", model.RoleUser)
	createRec := httptest.NewRecorder()
	mux.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create blog status=%d want 201 (%s)", createRec.Code, createRec.Body.String())
	}

	// Non-owner cannot update or delete blog (403)
	otherUpdateReq := withUser(httptest.NewRequest(http.MethodPut, "/api/blogs/1", bytes.NewBufferString(`{"title":"Hijacked"}`)), 99, "bob", model.RoleUser)
	otherUpdateRec := httptest.NewRecorder()
	mux.ServeHTTP(otherUpdateRec, otherUpdateReq)
	if otherUpdateRec.Code != http.StatusForbidden {
		t.Fatalf("non-owner PUT blog status=%d want 403", otherUpdateRec.Code)
	}

	// Owner can update blog (200)
	ownerUpdateReq := withUser(httptest.NewRequest(http.MethodPut, "/api/blogs/1", bytes.NewBufferString(`{"title":"Updated Tutorial"}`)), 10, "alice", model.RoleUser)
	ownerUpdateRec := httptest.NewRecorder()
	mux.ServeHTTP(ownerUpdateRec, ownerUpdateReq)
	if ownerUpdateRec.Code != http.StatusOK {
		t.Fatalf("owner PUT blog status=%d want 200", ownerUpdateRec.Code)
	}

	// Admin can approve blog; User gets 403
	userApproveReq := withUser(httptest.NewRequest(http.MethodPatch, "/api/blogs/2/status", bytes.NewBufferString(`{"status":"approved"}`)), 10, "alice", model.RoleUser)
	userApproveRec := httptest.NewRecorder()
	mux.ServeHTTP(userApproveRec, userApproveReq)
	if userApproveRec.Code != http.StatusForbidden {
		t.Fatalf("User PATCH status=%d want 403", userApproveRec.Code)
	}

	adminApproveReq := withUser(httptest.NewRequest(http.MethodPatch, "/api/blogs/2/status", bytes.NewBufferString(`{"status":"approved"}`)), 1, "admin", model.RoleAdmin)
	adminApproveRec := httptest.NewRecorder()
	mux.ServeHTTP(adminApproveRec, adminApproveReq)
	if adminApproveRec.Code != http.StatusOK {
		t.Fatalf("Admin PATCH status=%d want 200", adminApproveRec.Code)
	}

	// Admin can delete any blog
	adminDelReq := withUser(httptest.NewRequest(http.MethodDelete, "/api/blogs/1", nil), 1, "admin", model.RoleAdmin)
	adminDelRec := httptest.NewRecorder()
	mux.ServeHTTP(adminDelRec, adminDelReq)
	if adminDelRec.Code != http.StatusOK {
		t.Fatalf("Admin DELETE blog status=%d want 200", adminDelRec.Code)
	}
}

func TestCommentsAndProblemEditorials(t *testing.T) {
	store := newFakeBlogStore()
	bh := NewBlogHandlerWithStore(store)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/blogs/{id}/comments", bh.ListComments)
	mux.HandleFunc("POST /api/blogs/{id}/comments", bh.CreateComment)
	mux.HandleFunc("DELETE /api/blogs/{id}/comments/{commentId}", bh.DeleteComment)
	mux.HandleFunc("GET /api/problems/{id}/editorial", bh.GetProblemEditorial)
	mux.Handle("PUT /api/problems/{id}/editorial", middleware.RequireAdmin()(http.HandlerFunc(bh.UpsertProblemEditorial)))
	mux.Handle("DELETE /api/problems/{id}/editorial", middleware.RequireAdmin()(http.HandlerFunc(bh.DeleteProblemEditorial)))

	// Paginated comments list
	listReq := httptest.NewRequest(http.MethodGet, "/api/blogs/1/comments?page=1&limit=10", nil)
	listRec := httptest.NewRecorder()
	mux.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET comments status=%d want 200", listRec.Code)
	}

	// Create comment
	addReq := withUser(httptest.NewRequest(http.MethodPost, "/api/blogs/1/comments", bytes.NewBufferString(`{"content":"Nice explanation!"}`)), 20, "bob", model.RoleUser)
	addRec := httptest.NewRecorder()
	mux.ServeHTTP(addRec, addReq)
	if addRec.Code != http.StatusCreated {
		t.Fatalf("POST comment status=%d want 201", addRec.Code)
	}

	// Non-owner cannot delete comment (403)
	badDelReq := withUser(httptest.NewRequest(http.MethodDelete, "/api/blogs/1/comments/100", nil), 20, "bob", model.RoleUser)
	badDelRec := httptest.NewRecorder()
	mux.ServeHTTP(badDelRec, badDelReq)
	if badDelRec.Code != http.StatusForbidden {
		t.Fatalf("non-owner DELETE comment status=%d want 403", badDelRec.Code)
	}

	// Owner can delete comment (200)
	okDelReq := withUser(httptest.NewRequest(http.MethodDelete, "/api/blogs/1/comments/100", nil), 10, "alice", model.RoleUser)
	okDelRec := httptest.NewRecorder()
	mux.ServeHTTP(okDelRec, okDelReq)
	if okDelRec.Code != http.StatusOK {
		t.Fatalf("owner DELETE comment status=%d want 200", okDelRec.Code)
	}

	// Editorial GET public, PUT/DELETE Admin only
	edGetReq := httptest.NewRequest(http.MethodGet, "/api/problems/DEMO001/editorial", nil)
	edGetRec := httptest.NewRecorder()
	mux.ServeHTTP(edGetRec, edGetReq)
	if edGetRec.Code != http.StatusOK {
		t.Fatalf("GET editorial status=%d want 200", edGetRec.Code)
	}

	userUpsertReq := withUser(httptest.NewRequest(http.MethodPut, "/api/problems/DEMO001/editorial", bytes.NewBufferString(`{"title":"Editorial","content":"Detailed editorial text here."}`)), 10, "alice", model.RoleUser)
	userUpsertRec := httptest.NewRecorder()
	mux.ServeHTTP(userUpsertRec, userUpsertReq)
	if userUpsertRec.Code != http.StatusForbidden {
		t.Fatalf("User PUT editorial status=%d want 403", userUpsertRec.Code)
	}

	adminUpsertReq := withUser(httptest.NewRequest(http.MethodPut, "/api/problems/DEMO001/editorial", bytes.NewBufferString(`{"title":"Updated Editorial","content":"Detailed editorial text here."}`)), 1, "admin", model.RoleAdmin)
	adminUpsertRec := httptest.NewRecorder()
	mux.ServeHTTP(adminUpsertRec, adminUpsertReq)
	if adminUpsertRec.Code != http.StatusOK {
		t.Fatalf("Admin PUT editorial status=%d want 200", adminUpsertRec.Code)
	}

	adminDelEdReq := withUser(httptest.NewRequest(http.MethodDelete, "/api/problems/DEMO001/editorial", nil), 1, "admin", model.RoleAdmin)
	adminDelEdRec := httptest.NewRecorder()
	mux.ServeHTTP(adminDelEdRec, adminDelEdReq)
	if adminDelEdRec.Code != http.StatusOK {
		t.Fatalf("Admin DELETE editorial status=%d want 200", adminDelEdRec.Code)
	}
}

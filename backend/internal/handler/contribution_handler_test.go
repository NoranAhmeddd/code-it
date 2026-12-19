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
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
	"github.com/NoranAhmeddd/code-it/backend/internal/service"
	"github.com/gin-gonic/gin"
)

type fakeContributionCoordinator struct {
	submitFn func(ctx context.Context, authorUsername string, req model.ProblemContributionRequest) (*model.ProblemContribution, error)
	listFn   func(ctx context.Context, viewerUsername, viewerRole string, params model.ContributionQueryParams) (*model.PaginatedContributionsResponse, error)
	getFn    func(ctx context.Context, viewerUsername, viewerRole, idOrCode string) (*model.ProblemContribution, error)
	reviewFn func(ctx context.Context, reviewerUsername, reviewerRole, idOrCode, decision string) (*model.ProblemContribution, error)
}

func (f *fakeContributionCoordinator) SubmitContribution(ctx context.Context, authorUsername string, req model.ProblemContributionRequest) (*model.ProblemContribution, error) {
	return f.submitFn(ctx, authorUsername, req)
}

func (f *fakeContributionCoordinator) ListContributions(ctx context.Context, viewerUsername, viewerRole string, params model.ContributionQueryParams) (*model.PaginatedContributionsResponse, error) {
	return f.listFn(ctx, viewerUsername, viewerRole, params)
}

func (f *fakeContributionCoordinator) GetContribution(ctx context.Context, viewerUsername, viewerRole, idOrCode string) (*model.ProblemContribution, error) {
	return f.getFn(ctx, viewerUsername, viewerRole, idOrCode)
}

func (f *fakeContributionCoordinator) ReviewContribution(ctx context.Context, reviewerUsername, reviewerRole, idOrCode, decision string) (*model.ProblemContribution, error) {
	return f.reviewFn(ctx, reviewerUsername, reviewerRole, idOrCode, decision)
}

func setupContributionTestRouter(coord ContributionCoordinator) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	auth := middleware.RequireGinAuth()
	h := NewContributionHandler(coord)

	r.POST("/api/contributions/problems", auth, h.SubmitContribution)
	r.GET("/api/contributions/problems", auth, h.ListContributions)
	r.GET("/api/contributions/problems/pending", auth, h.ListPendingContributions)
	r.GET("/api/contributions/problems/:id", auth, h.GetContribution)
	r.POST("/api/contributions/problems/:id/approve", auth, h.ApproveContribution)
	r.POST("/api/contributions/problems/:id/reject", auth, h.RejectContribution)
	r.POST("/api/contributions/problems/:id/review", auth, h.ReviewContribution)
	r.PATCH("/api/contributions/problems/:id/review", auth, h.ReviewContribution)
	return r
}

func TestContributionHandlerSubmit(t *testing.T) {
	t.Run("requires authentication", func(t *testing.T) {
		r := setupContributionTestRouter(&fakeContributionCoordinator{})
		req := httptest.NewRequest(http.MethodPost, "/api/contributions/problems", bytes.NewBufferString(`{"title":"Two Sum","statement":"Add two numbers"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got status %d, want 401; body=%s", rec.Code, rec.Body.String())
		}
	})

	t.Run("submits contribution and returns 201 pending", func(t *testing.T) {
		svc := service.NewContributionService(&stubContributionRepo{
			createResp: &model.ProblemContribution{
				ProblemID:   42,
				ProblemCode: "P-CONT-42",
				Title:       "Two Sum",
				Statement:   "Add two numbers",
				Status:      "pending",
				Author:      "ahmed_cp",
			},
		})
		r := setupContributionTestRouter(svc)

		req := httptest.NewRequest(http.MethodPost, "/api/contributions/problems", bytes.NewBufferString(`{"title":"Two Sum","statement":"Add two numbers","tags":["Math"]}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Username", "ahmed_cp")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("got status %d, want 201; body=%s", rec.Code, rec.Body.String())
		}
		var body model.ProblemContribution
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if body.Status != "pending" || body.Author != "ahmed_cp" {
			t.Fatalf("unexpected contribution body: %+v", body)
		}
	})

	t.Run("returns 400 on invalid contribution data", func(t *testing.T) {
		svc := service.NewContributionService(&stubContributionRepo{})
		r := setupContributionTestRouter(svc)

		req := httptest.NewRequest(http.MethodPost, "/api/contributions/problems", bytes.NewBufferString(`{"title":"ab","statement":""}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Username", "ahmed_cp")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("got status %d, want 400; body=%s", rec.Code, rec.Body.String())
		}
	})
}

func TestContributionHandlerReviewAuthorization(t *testing.T) {
	t.Run("regular user cannot access pending queue or approve/reject", func(t *testing.T) {
		svc := service.NewContributionService(&stubContributionRepo{})
		r := setupContributionTestRouter(svc)

		endpoints := []struct {
			method string
			path   string
			body   string
		}{
			{http.MethodGet, "/api/contributions/problems/pending", ""},
			{http.MethodPost, "/api/contributions/problems/42/approve", ""},
			{http.MethodPost, "/api/contributions/problems/42/reject", ""},
			{http.MethodPatch, "/api/contributions/problems/42/review", `{"decision":"approved"}`},
		}

		for _, ep := range endpoints {
			req := httptest.NewRequest(ep.method, ep.path, bytes.NewBufferString(ep.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Username", "ahmed_cp")
			req.Header.Set("X-User-Role", "User")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s %s: got status %d, want 403; body=%s", ep.method, ep.path, rec.Code, rec.Body.String())
			}
		}
	})

	t.Run("admin can list pending, approve, and reject contributions", func(t *testing.T) {
		repo := &stubContributionRepo{
			listResp: &model.PaginatedContributionsResponse{
				Items:      []model.ProblemContribution{{ProblemID: 42, Status: "pending", Author: "ahmed_cp"}},
				Pagination: model.PaginationMeta{Page: 1, Limit: 20, Total: 1, TotalPages: 1},
			},
			reviewResp: &model.ProblemContribution{ProblemID: 42, Status: "approved", Author: "ahmed_cp"},
		}
		svc := service.NewContributionService(repo)
		r := setupContributionTestRouter(svc)

		req := httptest.NewRequest(http.MethodGet, "/api/contributions/problems/pending", nil)
		req.Header.Set("X-Username", "admin_demo")
		req.Header.Set("X-User-Role", "Admin")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("pending list: got status %d, want 200; body=%s", rec.Code, rec.Body.String())
		}

		req = httptest.NewRequest(http.MethodPost, "/api/contributions/problems/42/approve", nil)
		req.Header.Set("X-Username", "admin_demo")
		req.Header.Set("X-User-Role", "Admin")
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("approve: got status %d, want 200; body=%s", rec.Code, rec.Body.String())
		}
	})

	t.Run("returns 409 when contribution was already reviewed", func(t *testing.T) {
		repo := &stubContributionRepo{reviewErr: repository.ErrContributionAlreadyReviewed}
		svc := service.NewContributionService(repo)
		r := setupContributionTestRouter(svc)

		req := httptest.NewRequest(http.MethodPost, "/api/contributions/problems/42/reject", nil)
		req.Header.Set("X-Username", "admin_demo")
		req.Header.Set("X-User-Role", "Admin")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("got status %d, want 409; body=%s", rec.Code, rec.Body.String())
		}
		var errBody response.ErrorEnvelope
		if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil {
			t.Fatalf("decode error envelope: %v", err)
		}
		if errBody.Error.Code != "already_reviewed" {
			t.Fatalf("got code %q, want already_reviewed", errBody.Error.Code)
		}
	})
}

type stubContributionRepo struct {
	createResp *model.ProblemContribution
	createErr  error
	detailResp *model.ProblemContribution
	detailErr  error
	listResp   *model.PaginatedContributionsResponse
	listErr    error
	reviewResp *model.ProblemContribution
	reviewErr  error
}

func (s *stubContributionRepo) CreateContribution(_ context.Context, _ string, _ model.ProblemContributionRequest) (*model.ProblemContribution, error) {
	return s.createResp, s.createErr
}

func (s *stubContributionRepo) GetContributionByIdentifier(_ context.Context, _ string) (*model.ProblemContribution, error) {
	return s.detailResp, s.detailErr
}

func (s *stubContributionRepo) ListContributions(_ context.Context, _ model.ContributionQueryParams) (*model.PaginatedContributionsResponse, error) {
	return s.listResp, s.listErr
}

func (s *stubContributionRepo) ReviewContribution(_ context.Context, _, _ string) (*model.ProblemContribution, error) {
	return s.reviewResp, s.reviewErr
}

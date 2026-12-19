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

type fakeContributionStore struct {
	createdAuthor string
	createdReq    model.ProblemContributionRequest
	createResp    *model.ProblemContribution
	createErr     error

	gotID      string
	detailResp *model.ProblemContribution
	detailErr  error

	gotParams model.ContributionQueryParams
	listResp  *model.PaginatedContributionsResponse
	listErr   error

	reviewID     string
	reviewStatus string
	reviewResp   *model.ProblemContribution
	reviewErr    error
}

func (f *fakeContributionStore) CreateContribution(_ context.Context, authorUsername string, req model.ProblemContributionRequest) (*model.ProblemContribution, error) {
	f.createdAuthor = authorUsername
	f.createdReq = req
	if f.createResp != nil {
		return f.createResp, f.createErr
	}
	return &model.ProblemContribution{
		ProblemID:     1,
		ProblemCode:   "P-CONT-1",
		Title:         req.Title,
		Statement:     req.Statement,
		TimeLimitMS:   int64(req.TimeLimitMS),
		MemoryLimitMB: int64(req.MemoryLimitMB),
		Status:        "pending",
		Author:        authorUsername,
		Tags:          req.Tags,
	}, f.createErr
}

func (f *fakeContributionStore) GetContributionByIdentifier(_ context.Context, idOrCode string) (*model.ProblemContribution, error) {
	f.gotID = idOrCode
	return f.detailResp, f.detailErr
}

func (f *fakeContributionStore) ListContributions(_ context.Context, params model.ContributionQueryParams) (*model.PaginatedContributionsResponse, error) {
	f.gotParams = params
	return f.listResp, f.listErr
}

func (f *fakeContributionStore) ReviewContribution(_ context.Context, idOrCode, newStatus string) (*model.ProblemContribution, error) {
	f.reviewID = idOrCode
	f.reviewStatus = newStatus
	return f.reviewResp, f.reviewErr
}

func TestContributionServiceSubmit(t *testing.T) {
	ctx := context.Background()

	t.Run("normalizes defaults and stores pending contribution", func(t *testing.T) {
		store := &fakeContributionStore{}
		svc := NewContributionService(store)

		diff := 1500
		res, err := svc.SubmitContribution(ctx, "  ahmed_cp  ", model.ProblemContributionRequest{
			Title:            "  Sum of Two Numbers  ",
			Statement:        "  Given two integers A and B, output A + B.  ",
			DifficultyRating: &diff,
			Tags:             []string{"Math", "math", "  Implementation ", ""},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != "pending" {
			t.Fatalf("expected status pending, got %q", res.Status)
		}
		if store.createdAuthor != "ahmed_cp" {
			t.Fatalf("expected trimmed author ahmed_cp, got %q", store.createdAuthor)
		}
		if store.createdReq.TimeLimitMS != 2000 || store.createdReq.MemoryLimitMB != 256 {
			t.Fatalf("expected default limits 2000ms/256mb, got %d/%d", store.createdReq.TimeLimitMS, store.createdReq.MemoryLimitMB)
		}
		if len(store.createdReq.Tags) != 2 {
			t.Fatalf("expected 2 deduplicated tags, got %v", store.createdReq.Tags)
		}
	})

	t.Run("rejects invalid contribution payloads", func(t *testing.T) {
		svc := NewContributionService(&fakeContributionStore{})
		badDiff := 500

		cases := []struct {
			name string
			req  model.ProblemContributionRequest
		}{
			{
				name: "short title",
				req:  model.ProblemContributionRequest{Title: "AB", Statement: "Valid statement"},
			},
			{
				name: "empty statement",
				req:  model.ProblemContributionRequest{Title: "Valid Title", Statement: "   "},
			},
			{
				name: "invalid problem_code",
				req:  model.ProblemContributionRequest{ProblemCode: "bad code!", Title: "Valid Title", Statement: "Valid statement"},
			},
			{
				name: "difficulty out of range",
				req:  model.ProblemContributionRequest{Title: "Valid Title", Statement: "Valid statement", DifficultyRating: &badDiff},
			},
			{
				name: "time limit out of range",
				req:  model.ProblemContributionRequest{Title: "Valid Title", Statement: "Valid statement", TimeLimitMS: 50},
			},
			{
				name: "memory limit out of range",
				req:  model.ProblemContributionRequest{Title: "Valid Title", Statement: "Valid statement", MemoryLimitMB: 8},
			},
			{
				name: "incomplete example",
				req: model.ProblemContributionRequest{
					Title:     "Valid Title",
					Statement: "Valid statement",
					Examples:  []model.ProblemExampleInput{{InputData: "1 2", ExpectedOutput: ""}},
				},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := svc.SubmitContribution(ctx, "ahmed_cp", tc.req)
				var appErr *response.AppError
				if !errors.As(err, &appErr) || appErr.Status != http.StatusBadRequest {
					t.Fatalf("expected 400 AppError, got %v", err)
				}
			})
		}
	})

	t.Run("rejects unauthenticated submission", func(t *testing.T) {
		svc := NewContributionService(&fakeContributionStore{})
		_, err := svc.SubmitContribution(ctx, "", model.ProblemContributionRequest{
			Title:     "Valid Title",
			Statement: "Valid statement",
		})
		var appErr *response.AppError
		if !errors.As(err, &appErr) || appErr.Status != http.StatusUnauthorized {
			t.Fatalf("expected 401 AppError, got %v", err)
		}
	})
}

func TestContributionServiceReviewAndVisibility(t *testing.T) {
	ctx := context.Background()

	t.Run("non-admin cannot approve or reject", func(t *testing.T) {
		svc := NewContributionService(&fakeContributionStore{})
		_, err := svc.ReviewContribution(ctx, "ahmed_cp", "User", "1", "approved")
		var appErr *response.AppError
		if !errors.As(err, &appErr) || appErr.Status != http.StatusForbidden {
			t.Fatalf("expected 403 AppError, got %v", err)
		}
	})

	t.Run("admin can approve or reject with normalized decision", func(t *testing.T) {
		store := &fakeContributionStore{
			reviewResp: &model.ProblemContribution{ProblemID: 10, Status: "approved"},
		}
		svc := NewContributionService(store)

		res, err := svc.ReviewContribution(ctx, "admin_demo", "Admin", "10", "approve")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != "approved" || store.reviewStatus != "approved" || store.reviewID != "10" {
			t.Fatalf("unexpected review result: res=%+v store=(%s,%s)", res, store.reviewID, store.reviewStatus)
		}
	})

	t.Run("rejects invalid review decision", func(t *testing.T) {
		svc := NewContributionService(&fakeContributionStore{})
		_, err := svc.ReviewContribution(ctx, "admin_demo", "Admin", "10", "pending")
		var appErr *response.AppError
		if !errors.As(err, &appErr) || appErr.Status != http.StatusBadRequest {
			t.Fatalf("expected 400 AppError, got %v", err)
		}
	})

	t.Run("regular user list is scoped to own contributions", func(t *testing.T) {
		store := &fakeContributionStore{
			listResp: &model.PaginatedContributionsResponse{Items: []model.ProblemContribution{}},
		}
		svc := NewContributionService(store)

		if _, err := svc.ListContributions(ctx, "ahmed_cp", "User", model.ContributionQueryParams{Status: "pending"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if store.gotParams.Author != "ahmed_cp" {
			t.Fatalf("expected author filter ahmed_cp, got %q", store.gotParams.Author)
		}

		_, err := svc.ListContributions(ctx, "ahmed_cp", "User", model.ContributionQueryParams{Author: "omar_dev"})
		var appErr *response.AppError
		if !errors.As(err, &appErr) || appErr.Status != http.StatusForbidden {
			t.Fatalf("expected 403 when querying another user's contributions, got %v", err)
		}
	})

	t.Run("regular user cannot view another user's contribution", func(t *testing.T) {
		store := &fakeContributionStore{
			detailResp: &model.ProblemContribution{ProblemID: 5, Author: "omar_dev", Status: "pending"},
		}
		svc := NewContributionService(store)

		_, err := svc.GetContribution(ctx, "ahmed_cp", "User", "5")
		var appErr *response.AppError
		if !errors.As(err, &appErr) || appErr.Status != http.StatusForbidden {
			t.Fatalf("expected 403, got %v", err)
		}
	})

	t.Run("propagates nil db", func(t *testing.T) {
		svc := NewContributionService(nil)
		if _, err := svc.SubmitContribution(ctx, "ahmed_cp", model.ProblemContributionRequest{Title: "Test", Statement: "Body"}); !errors.Is(err, repository.ErrNilDB) {
			t.Fatalf("expected ErrNilDB, got %v", err)
		}
	})
}

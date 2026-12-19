package service

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/NoranAhmeddd/code-it/backend/internal/judge"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

type fakeSubmissionStore struct {
	createdReq model.CreateSubmissionRequest
	createResp *model.Submission
	createErr  error

	listParams model.SubmissionQueryParams
	listResp   *model.PaginatedSubmissionsResponse
	listErr    error

	detailID   int64
	detailResp *model.Submission
	detailErr  error

	langsResp []model.ProgrammingLanguage
	langsErr  error
}

func (f *fakeSubmissionStore) GetLanguages(_ context.Context) ([]model.ProgrammingLanguage, error) {
	return f.langsResp, f.langsErr
}

func (f *fakeSubmissionStore) GetSubmissionsFiltered(_ context.Context, params model.SubmissionQueryParams) (*model.PaginatedSubmissionsResponse, error) {
	f.listParams = params
	return f.listResp, f.listErr
}

func (f *fakeSubmissionStore) GetSubmissionByID(_ context.Context, submissionID int64) (*model.Submission, error) {
	f.detailID = submissionID
	return f.detailResp, f.detailErr
}

func (f *fakeSubmissionStore) CreateSubmission(_ context.Context, req model.CreateSubmissionRequest) (*model.Submission, error) {
	f.createdReq = req
	if f.createResp != nil {
		return f.createResp, f.createErr
	}
	return &model.Submission{
		SubmissionID: 15,
		Username:     req.Username,
		ProblemID:    3,
		ProblemCode:  req.ProblemCode,
		Language:     req.Language,
		SourceCode:   req.SourceCode,
		Verdict:      "QUEUE",
	}, f.createErr
}

func TestSubmissionServiceSubmitAndDispatch(t *testing.T) {
	ctx := context.Background()

	t.Run("validates, stores, and dispatches submission to judge", func(t *testing.T) {
		store := &fakeSubmissionStore{}
		q := judge.NewQueueDispatcher(4)
		svc := NewSubmissionService(store, nil, q)

		pid := int64(3)
		sub, err := svc.Submit(ctx, model.CreateSubmissionRequest{
			Username:   "ahmed_cp",
			ProblemID:  &pid,
			Language:   "Python",
			SourceCode: "print(sum(map(int, input().split())))",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if sub.SubmissionID != 15 || sub.Verdict != "QUEUE" {
			t.Fatalf("unexpected submission: %+v", sub)
		}

		select {
		case job := <-q.Jobs():
			if job.SubmissionID != 15 || job.Language != "Python" {
				t.Fatalf("unexpected dispatched job: %+v", job)
			}
		default:
			t.Fatal("expected submission to be dispatched to judge queue")
		}
	})

	t.Run("rejects invalid submission requests", func(t *testing.T) {
		svc := NewSubmissionService(&fakeSubmissionStore{}, nil, nil)
		badPID := int64(0)

		cases := []struct {
			name string
			req  model.CreateSubmissionRequest
		}{
			{"missing username", model.CreateSubmissionRequest{ProblemCode: "DEMO001", Language: "C++", SourceCode: "int main(){}"}},
			{"missing problem", model.CreateSubmissionRequest{Username: "ahmed_cp", Language: "C++", SourceCode: "int main(){}"}},
			{"non-positive problem_id", model.CreateSubmissionRequest{Username: "ahmed_cp", ProblemID: &badPID, Language: "C++", SourceCode: "int main(){}"}},
			{"missing language", model.CreateSubmissionRequest{Username: "ahmed_cp", ProblemCode: "DEMO001", SourceCode: "int main(){}"}},
			{"empty source code", model.CreateSubmissionRequest{Username: "ahmed_cp", ProblemCode: "DEMO001", Language: "C++", SourceCode: "   "}},
			{"oversized source code", model.CreateSubmissionRequest{Username: "ahmed_cp", ProblemCode: "DEMO001", Language: "C++", SourceCode: strings.Repeat("a", maxSubmissionSourceBytes+1)}},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := svc.Submit(ctx, tc.req)
				var appErr *response.AppError
				if !errors.As(err, &appErr) || appErr.Status != http.StatusBadRequest {
					t.Fatalf("expected 400 AppError, got %v", err)
				}
			})
		}
	})
}

func TestSubmissionServiceHistoryAndFilters(t *testing.T) {
	ctx := context.Background()

	t.Run("normalizes verdict filter and forwards problem/language filters", func(t *testing.T) {
		store := &fakeSubmissionStore{
			listResp: &model.PaginatedSubmissionsResponse{Items: []model.Submission{}},
		}
		svc := NewSubmissionService(store, nil, nil)

		_, err := svc.ListSubmissions(ctx, model.SubmissionQueryParams{
			Username: "ahmed_cp",
			Problem:  "DEMO001",
			Language: "C++",
			Verdict:  "ac",
			Page:     2,
			Limit:    50,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if store.listParams.Verdict != "AC" || store.listParams.Problem != "DEMO001" || store.listParams.Language != "C++" {
			t.Fatalf("unexpected forwarded params: %+v", store.listParams)
		}
	})

	t.Run("rejects invalid verdict filter", func(t *testing.T) {
		svc := NewSubmissionService(&fakeSubmissionStore{}, nil, nil)
		_, err := svc.ListSubmissions(ctx, model.SubmissionQueryParams{Verdict: "BOGUS"})
		var appErr *response.AppError
		if !errors.As(err, &appErr) || appErr.Status != http.StatusBadRequest {
			t.Fatalf("expected 400 AppError, got %v", err)
		}
	})

	t.Run("propagates nil db", func(t *testing.T) {
		svc := NewSubmissionService(nil, nil, nil)
		if _, err := svc.GetSubmissionByID(ctx, 1); !errors.Is(err, repository.ErrNilDB) {
			t.Fatalf("expected ErrNilDB, got %v", err)
		}
	})
}

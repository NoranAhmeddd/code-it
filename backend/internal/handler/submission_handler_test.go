package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NoranAhmeddd/code-it/backend/internal/judge"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/service"
)

type stubSubmissionStore struct {
	createdReq model.CreateSubmissionRequest
	createResp *model.Submission
	createErr  error

	listParams model.SubmissionQueryParams
	listResp   *model.PaginatedSubmissionsResponse
	listErr    error

	detailResp *model.Submission
	detailErr  error

	langsResp []model.ProgrammingLanguage
	langsErr  error
}

func (s *stubSubmissionStore) GetLanguages(_ context.Context) ([]model.ProgrammingLanguage, error) {
	return s.langsResp, s.langsErr
}

func (s *stubSubmissionStore) GetSubmissionsFiltered(_ context.Context, params model.SubmissionQueryParams) (*model.PaginatedSubmissionsResponse, error) {
	s.listParams = params
	return s.listResp, s.listErr
}

func (s *stubSubmissionStore) GetSubmissionByID(_ context.Context, _ int64) (*model.Submission, error) {
	return s.detailResp, s.detailErr
}

func (s *stubSubmissionStore) CreateSubmission(_ context.Context, req model.CreateSubmissionRequest) (*model.Submission, error) {
	s.createdReq = req
	return s.createResp, s.createErr
}

func TestSubmissionHandlerCreateAndDispatch(t *testing.T) {
	t.Run("creates submission using auth header username and dispatches to judge", func(t *testing.T) {
		store := &stubSubmissionStore{
			createResp: &model.Submission{
				SubmissionID: 88,
				Username:     "ahmed_cp",
				ProblemID:    12,
				ProblemCode:  "DEMO001",
				Language:     "C++",
				SourceCode:   "int main(){return 0;}",
				Verdict:      "QUEUE",
			},
		}
		q := judge.NewQueueDispatcher(4)
		svc := service.NewSubmissionService(store, nil, q)
		h := NewSubmissionHandlerWithService(svc)

		req := httptest.NewRequest(http.MethodPost, "/api/submissions", bytes.NewBufferString(`{"problem_id":12,"language":"C++","source_code":"int main(){return 0;}"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Username", "ahmed_cp")
		rec := httptest.NewRecorder()
		h.CreateSubmission(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("got status %d, want 201; body=%s", rec.Code, rec.Body.String())
		}
		if store.createdReq.Username != "ahmed_cp" {
			t.Fatalf("expected username ahmed_cp, got %q", store.createdReq.Username)
		}

		select {
		case job := <-q.Jobs():
			if job.SubmissionID != 88 {
				t.Fatalf("expected dispatched submission 88, got %d", job.SubmissionID)
			}
		default:
			t.Fatal("expected submission to be dispatched to judge")
		}
	})

	t.Run("returns 400 for unsupported programming language", func(t *testing.T) {
		store := &stubSubmissionStore{createErr: repository.ErrUnsupportedLanguage}
		svc := service.NewSubmissionService(store, nil, nil)
		h := NewSubmissionHandlerWithService(svc)

		req := httptest.NewRequest(http.MethodPost, "/api/submissions", bytes.NewBufferString(`{"username":"ahmed_cp","problem_code":"DEMO001","language":"Brainfuck","source_code":"+++"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.CreateSubmission(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("got status %d, want 400; body=%s", rec.Code, rec.Body.String())
		}
	})

	t.Run("prevents impersonating another user when authenticated as regular User", func(t *testing.T) {
		svc := service.NewSubmissionService(&stubSubmissionStore{}, nil, nil)
		h := NewSubmissionHandlerWithService(svc)

		req := httptest.NewRequest(http.MethodPost, "/api/submissions", bytes.NewBufferString(`{"username":"omar_dev","problem_code":"DEMO001","language":"C++","source_code":"int main(){}"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Username", "ahmed_cp")
		req.Header.Set("X-User-Role", "User")
		rec := httptest.NewRecorder()
		h.CreateSubmission(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("got status %d, want 403; body=%s", rec.Code, rec.Body.String())
		}
	})
}

func TestSubmissionHandlerHistoryAndDetail(t *testing.T) {
	t.Run("filters submissions by problem, language, and verdict", func(t *testing.T) {
		store := &stubSubmissionStore{
			listResp: &model.PaginatedSubmissionsResponse{
				Items:      []model.Submission{{SubmissionID: 1, ProblemCode: "DEMO001", Language: "Python", Verdict: "AC"}},
				Pagination: model.PaginationMeta{Page: 1, Limit: 20, Total: 1, TotalPages: 1},
			},
		}
		svc := service.NewSubmissionService(store, nil, nil)
		h := NewSubmissionHandlerWithService(svc)

		req := httptest.NewRequest(http.MethodGet, "/api/submissions?problem=DEMO001&language=Python&verdict=AC&page=1&limit=10", nil)
		rec := httptest.NewRecorder()
		h.GetSubmissions(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want 200; body=%s", rec.Code, rec.Body.String())
		}
		if store.listParams.Problem != "DEMO001" || store.listParams.Language != "Python" || store.listParams.Verdict != "AC" {
			t.Fatalf("unexpected filter params: %+v", store.listParams)
		}
	})

	t.Run("GetMySubmissions requires auth and scopes to caller", func(t *testing.T) {
		store := &stubSubmissionStore{
			listResp: &model.PaginatedSubmissionsResponse{Items: []model.Submission{}},
		}
		svc := service.NewSubmissionService(store, nil, nil)
		h := NewSubmissionHandlerWithService(svc)

		req := httptest.NewRequest(http.MethodGet, "/api/submissions/my", nil)
		rec := httptest.NewRecorder()
		h.GetMySubmissions(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 without auth, got %d", rec.Code)
		}

		req = httptest.NewRequest(http.MethodGet, "/api/submissions/my?verdict=WA", nil)
		req.Header.Set("X-Username", "ahmed_cp")
		rec = httptest.NewRecorder()
		h.GetMySubmissions(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d; body=%s", rec.Code, rec.Body.String())
		}
		if store.listParams.Username != "ahmed_cp" || store.listParams.Verdict != "WA" {
			t.Fatalf("unexpected params: %+v", store.listParams)
		}
	})

	t.Run("GetSubmission returns submission detail and 404 when missing", func(t *testing.T) {
		store := &stubSubmissionStore{
			detailResp: &model.Submission{
				SubmissionID: 55,
				ProblemCode:  "DEMO001",
				Verdict:      "AC",
				TestResults:  []model.SubmissionTestResult{{ResultID: 1, TestCaseID: 10, Verdict: "AC"}},
			},
		}
		svc := service.NewSubmissionService(store, nil, nil)
		h := NewSubmissionHandlerWithService(svc)

		mux := http.NewServeMux()
		mux.HandleFunc("GET /api/submissions/{id}", h.GetSubmission)

		req := httptest.NewRequest(http.MethodGet, "/api/submissions/55", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want 200; body=%s", rec.Code, rec.Body.String())
		}
		var body model.Submission
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode submission: %v", err)
		}
		if body.SubmissionID != 55 || len(body.TestResults) != 1 {
			t.Fatalf("unexpected submission detail: %+v", body)
		}

		store.detailResp = nil
		store.detailErr = repository.ErrNotFound
		req = httptest.NewRequest(http.MethodGet, "/api/submissions/999", nil)
		rec = httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("got status %d, want 404", rec.Code)
		}
	})
}

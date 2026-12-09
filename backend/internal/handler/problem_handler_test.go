package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

type fakeProblemStore struct {
	gotParams      model.ProblemQueryParams
	listResp       *model.PaginatedProblemsResponse
	listErr        error
	detailResp     *model.Problem
	detailErr      error
	userStatusResp *string
	userStatusErr  error
	tagsResp       []repository.TagSummary
	tagsErr        error
}

func (f *fakeProblemStore) GetProblems(_ context.Context, params model.ProblemQueryParams) (*model.PaginatedProblemsResponse, error) {
	f.gotParams = params
	return f.listResp, f.listErr
}

func (f *fakeProblemStore) GetProblemByIdentifier(_ context.Context, _ string) (*model.Problem, error) {
	return f.detailResp, f.detailErr
}

func (f *fakeProblemStore) GetProblemUserStatus(_ context.Context, _ int64, _ string) (*string, error) {
	return f.userStatusResp, f.userStatusErr
}

func (f *fakeProblemStore) GetAllTags(_ context.Context) ([]repository.TagSummary, error) {
	return f.tagsResp, f.tagsErr
}

func TestProblemHandlerGetAllProblems(t *testing.T) {
	t.Run("parses filters pagination tags and user status", func(t *testing.T) {
		code := "DEMO001"
		solved := "solved"
		store := &fakeProblemStore{
			listResp: &model.PaginatedProblemsResponse{
				Items: []model.Problem{
					{ProblemID: 1, ProblemCode: &code, UserStatus: &solved, Tags: []string{"Math", "Arrays"}},
				},
				Pagination: model.PaginationMeta{Page: 2, Limit: 100, Total: 101, TotalPages: 2},
			},
		}
		h := NewProblemHandlerWithStore(store)

		req := httptest.NewRequest(
			http.MethodGet,
			"/api/problems?page=2&limit=250&search=sum&difficulty=easy&min_rating=800&max_rating=1300&tags=Math,Arrays&tag=Implementation&division=Division+4&user=ahmed_cp&user_status=solved&sort=rating&order=asc",
			nil,
		)
		rec := httptest.NewRecorder()
		h.GetAllProblems(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want 200; body=%s", rec.Code, rec.Body.String())
		}
		if store.gotParams.Page != 2 || store.gotParams.Limit != 100 {
			t.Fatalf("unexpected pagination params: page=%d limit=%d", store.gotParams.Page, store.gotParams.Limit)
		}
		if store.gotParams.Search != "sum" || store.gotParams.Difficulty != "easy" || store.gotParams.Division != "Division 4" {
			t.Fatalf("unexpected filter params: %+v", store.gotParams)
		}
		if len(store.gotParams.Tags) != 3 {
			t.Fatalf("expected 3 deduplicated tags, got %v", store.gotParams.Tags)
		}
		if store.gotParams.Username != "ahmed_cp" || store.gotParams.UserStatus != "solved" {
			t.Fatalf("unexpected viewer params: %+v", store.gotParams)
		}
	})

	t.Run("rejects invalid query params with 400", func(t *testing.T) {
		h := NewProblemHandlerWithStore(&fakeProblemStore{})
		badURLs := []string{
			"/api/problems?page=0",
			"/api/problems?limit=abc",
			"/api/problems?min_rating=1800&max_rating=1000",
			"/api/problems?difficulty=extreme",
			"/api/problems?user_status=solved",
			"/api/problems?sort=unknown",
			"/api/problems?order=up",
		}
		for _, u := range badURLs {
			req := httptest.NewRequest(http.MethodGet, u, nil)
			rec := httptest.NewRecorder()
			h.GetAllProblems(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: got status %d, want 400", u, rec.Code)
			}
		}
	})
}

func TestProblemHandlerDetailAndTags(t *testing.T) {
	t.Run("GET /api/problems/{id} enriches user_status and returns 404 when missing", func(t *testing.T) {
		code := "DEMO001"
		attempted := "attempted"
		store := &fakeProblemStore{
			detailResp:     &model.Problem{ProblemID: 1, ProblemCode: &code, Tags: []string{"Math"}},
			userStatusResp: &attempted,
		}
		h := NewProblemHandlerWithStore(store)

		mux := http.NewServeMux()
		mux.HandleFunc("GET /api/problems/{id}", h.GetProblem)

		req := httptest.NewRequest(http.MethodGet, "/api/problems/DEMO001?user=ahmed_cp", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want 200", rec.Code)
		}
		var body model.Problem
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if body.UserStatus == nil || *body.UserStatus != "attempted" {
			t.Fatalf("expected user_status=attempted, got %v", body.UserStatus)
		}

		store.detailResp = nil
		store.detailErr = repository.ErrNotFound
		reqMissing := httptest.NewRequest(http.MethodGet, "/api/problems/UNKNOWN", nil)
		recMissing := httptest.NewRecorder()
		mux.ServeHTTP(recMissing, reqMissing)
		if recMissing.Code != http.StatusNotFound {
			t.Fatalf("got status %d, want 404", recMissing.Code)
		}
		var errBody response.ErrorEnvelope
		if err := json.Unmarshal(recMissing.Body.Bytes(), &errBody); err != nil {
			t.Fatalf("decode error failed: %v", err)
		}
		if errBody.Error.Code != "not_found" {
			t.Fatalf("got code %q, want not_found", errBody.Error.Code)
		}
	})

	t.Run("GET /api/tags returns tag items", func(t *testing.T) {
		store := &fakeProblemStore{
			tagsResp: []repository.TagSummary{{TagID: 1, TagName: "Math", ProblemCount: 4}},
		}
		h := NewProblemHandlerWithStore(store)
		req := httptest.NewRequest(http.MethodGet, "/api/tags", nil)
		rec := httptest.NewRecorder()
		h.GetTags(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want 200", rec.Code)
		}
	})
}

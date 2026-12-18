package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/service"
)

type fakeContestStore struct {
	contestsResp []model.Contest
	detailResp   *model.ContestDetailResponse
	registerErr  error
	registeredAs string
}

func (f *fakeContestStore) GetContests(_ context.Context, _ string, _ bool) ([]model.Contest, error) {
	return f.contestsResp, nil
}

func (f *fakeContestStore) GetContestDetail(_ context.Context, _, _ string) (*model.ContestDetailResponse, error) {
	return f.detailResp, nil
}

func (f *fakeContestStore) RegisterParticipant(_ context.Context, _, username string) error {
	f.registeredAs = username
	return f.registerErr
}

type fakeStandingsCoordinator struct {
	resp *model.ContestStandingsResponse
	err  error
}

func (f *fakeStandingsCoordinator) GetStandings(_ context.Context, _ string) (*model.ContestStandingsResponse, error) {
	return f.resp, f.err
}

func (f *fakeStandingsCoordinator) ResolveRoom(_ context.Context, _ string) (string, *model.ContestStandingsResponse, error) {
	return "contest:1", f.resp, f.err
}

func (f *fakeStandingsCoordinator) RecalculateAndBroadcast(_ context.Context, _ string, _ *int64) (*model.ContestStandingsResponse, error) {
	return f.resp, f.err
}

type fakeSubmissionWorkflow struct {
	subResp   *model.Submission
	submitReq model.CreateSubmissionRequest
	submitErr error
	judgeResp *model.JudgeSubmissionResponse
	judgeErr  error
}

func (f *fakeSubmissionWorkflow) SubmitAndMaybeBroadcast(_ context.Context, req model.CreateSubmissionRequest) (*model.Submission, error) {
	f.submitReq = req
	return f.subResp, f.submitErr
}

func (f *fakeSubmissionWorkflow) JudgeSubmission(_ context.Context, _ int64, _ model.JudgeSubmissionRequest) (*model.JudgeSubmissionResponse, error) {
	return f.judgeResp, f.judgeErr
}

func TestContestAndSubmissionHandlers(t *testing.T) {
	standingsResp := &model.ContestStandingsResponse{
		ContestID:   1,
		ContestCode: "DEMO-CF-001",
		ScoringType: "ICPC",
		Sequence:    3,
		Standings:   []model.ContestStandingRow{{Rank: 1, Username: "ahmed_cp", Solved: 2, Penalty: 40, TotalScore: 1500}},
	}

	cStore := &fakeContestStore{
		detailResp: &model.ContestDetailResponse{
			Contest: model.Contest{ContestID: 1, ContestCode: "DEMO-CF-001"},
		},
	}
	ch := NewContestHandlerWithDeps(cStore, &fakeStandingsCoordinator{resp: standingsResp}, nil, "*")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/contests/{id}/standings", ch.GetStandings)
	mux.HandleFunc("POST /api/contests/{id}/recalculate", ch.RecalculateStandings)
	mux.HandleFunc("POST /api/contests/{id}/register", ch.RegisterParticipant)

	req := httptest.NewRequest(http.MethodGet, "/api/contests/DEMO-CF-001/standings", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET standings status=%d want 200", rec.Code)
	}

	regBody := bytes.NewBufferString(`{"username":"ahmed_cp"}`)
	regReq := httptest.NewRequest(http.MethodPost, "/api/contests/DEMO-CF-001/register", regBody)
	regRec := httptest.NewRecorder()
	mux.ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusOK || cStore.registeredAs != "ahmed_cp" {
		t.Fatalf("register status=%d user=%q", regRec.Code, cStore.registeredAs)
	}

	sh := NewSubmissionHandlerWithDepsAndCallbackToken(nil, &fakeSubmissionWorkflow{
		judgeResp: &model.JudgeSubmissionResponse{
			Submission: &model.Submission{SubmissionID: 10, Verdict: "AC"},
			Standings:  standingsResp,
		},
	}, "test-callback-token-must-be-at-least-32-chars")
	mux.HandleFunc("PATCH /api/submissions/{id}/judge", sh.JudgeSubmission)

	judgeReq := httptest.NewRequest(http.MethodPatch, "/api/submissions/10/judge", bytes.NewBufferString(`{"verdict":"AC","passed_test_cases":3,"total_test_cases":3}`))
	judgeReq.Header.Set("Authorization", "Bearer test-callback-token-must-be-at-least-32-chars")
	judgeRec := httptest.NewRecorder()
	mux.ServeHTTP(judgeRec, judgeReq)
	if judgeRec.Code != http.StatusOK {
		t.Fatalf("judge status=%d want 200 body=%s", judgeRec.Code, judgeRec.Body.String())
	}
	var out model.JudgeSubmissionResponse
	if err := json.Unmarshal(judgeRec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if out.Standings == nil || out.Standings.Sequence != 3 {
		t.Fatalf("expected recalculated standings in judge response, got %+v", out.Standings)
	}

	badVerdictReq := httptest.NewRequest(http.MethodPatch, "/api/submissions/10/judge", bytes.NewBufferString(`{"verdict":"BOGUS"}`))
	badVerdictReq.Header.Set("Authorization", "Bearer test-callback-token-must-be-at-least-32-chars")
	badVerdictRec := httptest.NewRecorder()
	mux.ServeHTTP(badVerdictRec, badVerdictReq)
	if badVerdictRec.Code != http.StatusBadRequest {
		t.Fatalf("invalid verdict status=%d want 400", badVerdictRec.Code)
	}

	shMissing := NewSubmissionHandlerWithDepsAndCallbackToken(nil, &fakeSubmissionWorkflow{judgeErr: repository.ErrNotFound}, "test-callback-token-must-be-at-least-32-chars")
	muxMissing := http.NewServeMux()
	muxMissing.HandleFunc("PATCH /api/submissions/{id}/judge", shMissing.JudgeSubmission)
	notFoundReq := httptest.NewRequest(http.MethodPatch, "/api/submissions/999/judge", bytes.NewBufferString(`{"verdict":"WA"}`))
	notFoundReq.Header.Set("Authorization", "Bearer test-callback-token-must-be-at-least-32-chars")
	notFoundRec := httptest.NewRecorder()
	muxMissing.ServeHTTP(notFoundRec, notFoundReq)
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("missing submission status=%d want 404 (err type %v)", notFoundRec.Code, service.ErrInvalidVerdict)
	}
}

func TestSubmissionHandlerRestrictsLanguageAndRequiresTestCases(t *testing.T) {
	workflow := &fakeSubmissionWorkflow{subResp: &model.Submission{SubmissionID: 1, Language: "C++", Verdict: "QUEUE"}}
	handler := NewSubmissionHandlerWithDeps(nil, workflow)

	unsupportedReq := httptest.NewRequest(http.MethodPost, "/api/submissions", bytes.NewBufferString(
		`{"username":"student","problem_code":"DEMO001","language":"Python","source_code":"print(1)"}`,
	))
	unsupportedRec := httptest.NewRecorder()
	handler.CreateSubmission(unsupportedRec, unsupportedReq)
	if unsupportedRec.Code != http.StatusBadRequest {
		t.Fatalf("Python submission status=%d want 400", unsupportedRec.Code)
	}
	if workflow.submitReq.SourceCode != "" {
		t.Fatal("unsupported language request must not reach submission workflow")
	}

	cppReq := httptest.NewRequest(http.MethodPost, "/api/submissions", bytes.NewBufferString(
		`{"username":"student","problem_code":"DEMO001","language":"cpp","source_code":"int main() { return 0; }"}`,
	))
	cppRec := httptest.NewRecorder()
	handler.CreateSubmission(cppRec, cppReq)
	if cppRec.Code != http.StatusCreated || workflow.submitReq.Language != "C++" {
		t.Fatalf("C++ submission status=%d normalized language=%q", cppRec.Code, workflow.submitReq.Language)
	}

	workflow.submitErr = repository.ErrNoTestCases
	noTestsReq := httptest.NewRequest(http.MethodPost, "/api/submissions", bytes.NewBufferString(
		`{"username":"student","problem_code":"DEMO001","language":"C++","source_code":"int main() { return 0; }"}`,
	))
	noTestsRec := httptest.NewRecorder()
	handler.CreateSubmission(noTestsRec, noTestsReq)
	if noTestsRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("submission without tests status=%d want 422", noTestsRec.Code)
	}
}

func TestJudgeCallbackRequiresSharedSecret(t *testing.T) {
	handler := NewSubmissionHandlerWithDepsAndCallbackToken(
		nil,
		&fakeSubmissionWorkflow{judgeResp: &model.JudgeSubmissionResponse{Submission: &model.Submission{SubmissionID: 1}}},
		"shared-secret-must-be-at-least-32-characters",
	)
	req := httptest.NewRequest(http.MethodPost, "/api/submissions/1/judge", bytes.NewBufferString(
		`{"verdict":"AC","passed_test_cases":1,"total_test_cases":1}`,
	))
	rec := httptest.NewRecorder()
	handler.JudgeSubmission(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("callback without secret status=%d want 401", rec.Code)
	}

	handler = NewSubmissionHandlerWithDepsAndCallbackToken(
		nil,
		&fakeSubmissionWorkflow{},
		"short",
	)
	rec = httptest.NewRecorder()
	handler.JudgeSubmission(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("callback with a weak configured secret status=%d want 503", rec.Code)
	}
}

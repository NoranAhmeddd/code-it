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
	"github.com/NoranAhmeddd/code-it/backend/internal/service"
)

type fakeContestStore struct {
	contestsResp     []model.Contest
	detailResp       *model.ContestDetailResponse
	participantsResp []model.ContestParticipant
	participantsErr  error
	registerErr      error
	unregisterErr    error
	registeredAs     string
	unregisteredAs   string
}

func (f *fakeContestStore) GetContests(_ context.Context, _ string, _ bool) ([]model.Contest, error) {
	return f.contestsResp, nil
}

func (f *fakeContestStore) GetContestDetail(_ context.Context, _, _ string) (*model.ContestDetailResponse, error) {
	return f.detailResp, nil
}

func (f *fakeContestStore) GetParticipants(_ context.Context, _ string) ([]model.ContestParticipant, error) {
	if f.participantsErr != nil {
		return nil, f.participantsErr
	}
	return f.participantsResp, nil
}

func (f *fakeContestStore) GetContestAccessInfo(_ context.Context, _ string, _ int64) (*repository.ContestAccessInfo, error) {
	return &repository.ContestAccessInfo{
		ContestID:     1,
		ReviewStatus:  "approved",
		Status:        "active",
		IsParticipant: true,
	}, nil
}

func (f *fakeContestStore) RegisterParticipant(_ context.Context, _, username string) error {
	f.registeredAs = username
	return f.registerErr
}

func (f *fakeContestStore) UnregisterParticipant(_ context.Context, _, username string) error {
	f.unregisteredAs = username
	return f.unregisterErr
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
		participantsResp: []model.ContestParticipant{
			{UserID: 7, Username: "ahmed_cp", Rating: 1650, RegisteredAt: "2026-12-10T10:00:00Z"},
		},
	}
	ch := NewContestHandlerWithDeps(cStore, &fakeStandingsCoordinator{resp: standingsResp}, nil, "*")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/contests/{id}/standings", ch.GetStandings)
	mux.HandleFunc("GET /api/contests/{id}/participants", ch.GetParticipants)
	mux.Handle("POST /api/contests/{id}/recalculate", middleware.RequireAdmin()(http.HandlerFunc(ch.RecalculateStandings)))
	mux.HandleFunc("POST /api/contests/{id}/register", ch.RegisterParticipant)
	mux.HandleFunc("DELETE /api/contests/{id}/register", ch.UnregisterParticipant)

	// Public participants endpoint returns 200 with items, and 404 when contest missing
	partReq := httptest.NewRequest(http.MethodGet, "/api/contests/DEMO-CF-001/participants", nil)
	partRec := httptest.NewRecorder()
	mux.ServeHTTP(partRec, partReq)
	if partRec.Code != http.StatusOK {
		t.Fatalf("GET participants status=%d want 200", partRec.Code)
	}
	var partOut struct {
		Items []model.ContestParticipant `json:"items"`
	}
	if err := json.Unmarshal(partRec.Body.Bytes(), &partOut); err != nil {
		t.Fatalf("decode participants failed: %v", err)
	}
	if len(partOut.Items) != 1 || partOut.Items[0].Username != "ahmed_cp" {
		t.Fatalf("unexpected participants payload: %+v", partOut.Items)
	}

	cStore.participantsErr = repository.ErrNotFound
	missingPartReq := httptest.NewRequest(http.MethodGet, "/api/contests/UNKNOWN/participants", nil)
	missingPartRec := httptest.NewRecorder()
	mux.ServeHTTP(missingPartRec, missingPartReq)
	if missingPartRec.Code != http.StatusNotFound {
		t.Fatalf("GET missing participants status=%d want 404", missingPartRec.Code)
	}
	cStore.participantsErr = nil

	// Recalculate requires Admin role (User gets 403, Admin gets 200)
	userRecalcReq := httptest.NewRequest(http.MethodPost, "/api/contests/DEMO-CF-001/recalculate", nil)
	userRecalcReq = userRecalcReq.WithContext(middleware.WithAuthenticatedUser(userRecalcReq.Context(), &model.AuthUser{
		UserID: 1, Username: "ahmed_cp", Role: model.RoleUser, IsActive: true,
	}))
	userRecalcRec := httptest.NewRecorder()
	mux.ServeHTTP(userRecalcRec, userRecalcReq)
	if userRecalcRec.Code != http.StatusForbidden {
		t.Fatalf("User recalculate status=%d want 403", userRecalcRec.Code)
	}

	adminRecalcReq := httptest.NewRequest(http.MethodPost, "/api/contests/DEMO-CF-001/recalculate", nil)
	adminRecalcReq = adminRecalcReq.WithContext(middleware.WithAuthenticatedUser(adminRecalcReq.Context(), &model.AuthUser{
		UserID: 2, Username: "admin_demo", Role: model.RoleAdmin, IsActive: true,
	}))
	adminRecalcRec := httptest.NewRecorder()
	mux.ServeHTTP(adminRecalcRec, adminRecalcReq)
	if adminRecalcRec.Code != http.StatusOK {
		t.Fatalf("Admin recalculate status=%d want 200", adminRecalcRec.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/contests/DEMO-CF-001/standings", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET standings status=%d want 200", rec.Code)
	}

	// Standings before start_time returns 403 contest_not_started
	preStartCoord := &fakeStandingsCoordinator{err: repository.ErrContestNotStarted}
	preCh := NewContestHandlerWithDeps(cStore, preStartCoord, nil, "*")
	preReq := httptest.NewRequest(http.MethodGet, "/api/contests/UPCOMING/standings", nil)
	preReq.SetPathValue("id", "UPCOMING")
	preRec := httptest.NewRecorder()
	preCh.GetStandings(preRec, preReq)
	if preRec.Code != http.StatusForbidden {
		t.Fatalf("pre-start GET standings status=%d want 403", preRec.Code)
	}

	// Unauthenticated register returns 401
	unauthReq := httptest.NewRequest(http.MethodPost, "/api/contests/DEMO-CF-001/register", bytes.NewBufferString(`{"username":"spoofed"}`))
	unauthRec := httptest.NewRecorder()
	mux.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated register status=%d want 401", unauthRec.Code)
	}

	// Authenticated register derives identity from context, ignoring client body
	regReq := httptest.NewRequest(http.MethodPost, "/api/contests/DEMO-CF-001/register", bytes.NewBufferString(`{"username":"spoofed"}`))
	regReq = regReq.WithContext(middleware.WithAuthenticatedUser(regReq.Context(), &model.AuthUser{
		UserID:   1,
		Username: "ahmed_cp",
		Role:     model.RoleUser,
		IsActive: true,
	}))
	regRec := httptest.NewRecorder()
	mux.ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusOK || cStore.registeredAs != "ahmed_cp" {
		t.Fatalf("register status=%d user=%q", regRec.Code, cStore.registeredAs)
	}

	// Duplicate registration returns 409
	cStore.registerErr = repository.ErrAlreadyRegistered
	dupReq := httptest.NewRequest(http.MethodPost, "/api/contests/DEMO-CF-001/register", nil)
	dupReq = dupReq.WithContext(middleware.WithAuthenticatedUser(dupReq.Context(), &model.AuthUser{
		UserID: 1, Username: "ahmed_cp", Role: model.RoleUser, IsActive: true,
	}))
	dupRec := httptest.NewRecorder()
	mux.ServeHTTP(dupRec, dupReq)
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("duplicate register status=%d want 409", dupRec.Code)
	}
	cStore.registerErr = nil

	// Unregister before contest starts succeeds
	unregReq := httptest.NewRequest(http.MethodDelete, "/api/contests/DEMO-CF-001/register", nil)
	unregReq = unregReq.WithContext(middleware.WithAuthenticatedUser(unregReq.Context(), &model.AuthUser{
		UserID: 1, Username: "ahmed_cp", Role: model.RoleUser, IsActive: true,
	}))
	unregRec := httptest.NewRecorder()
	mux.ServeHTTP(unregRec, unregReq)
	if unregRec.Code != http.StatusOK || cStore.unregisteredAs != "ahmed_cp" {
		t.Fatalf("unregister status=%d user=%q", unregRec.Code, cStore.unregisteredAs)
	}

	// Unregister after contest starts returns 409
	cStore.unregisterErr = repository.ErrContestAlreadyStarted
	startedReq := httptest.NewRequest(http.MethodDelete, "/api/contests/DEMO-CF-001/register", nil)
	startedReq = startedReq.WithContext(middleware.WithAuthenticatedUser(startedReq.Context(), &model.AuthUser{
		UserID: 1, Username: "ahmed_cp", Role: model.RoleUser, IsActive: true,
	}))
	startedRec := httptest.NewRecorder()
	mux.ServeHTTP(startedRec, startedReq)
	if startedRec.Code != http.StatusConflict {
		t.Fatalf("unregister after start status=%d want 409", startedRec.Code)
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

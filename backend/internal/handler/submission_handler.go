package handler

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/judge"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
	"github.com/NoranAhmeddd/code-it/backend/internal/service"
)

// SubmissionReadStore abstracts submission listing & language queries.
type SubmissionReadStore interface {
	GetLanguages(ctx context.Context) ([]model.ProgrammingLanguage, error)
	GetSubmissions(ctx context.Context, username, problemCodeOrID, contestCodeOrID string) ([]model.Submission, error)
}

// SubmissionWorkflow abstracts submission creation and judge result processing.
type SubmissionWorkflow interface {
	SubmitAndMaybeBroadcast(ctx context.Context, req model.CreateSubmissionRequest) (*model.Submission, error)
	JudgeSubmission(ctx context.Context, submissionID int64, req model.JudgeSubmissionRequest) (*model.JudgeSubmissionResponse, error)
}

type SubmissionHandler struct {
	readStore     SubmissionReadStore
	workflow      SubmissionWorkflow
	callbackToken string
	service       *service.SubmissionService
}

func NewSubmissionHandlerWithService(submissionService *service.SubmissionService) *SubmissionHandler {
	return &SubmissionHandler{service: submissionService}
}

func NewSubmissionHandler(
	repo *repository.SubmissionRepository,
	workflow *service.ContestStandingsService,
) *SubmissionHandler {
	return NewSubmissionHandlerWithCallbackToken(repo, workflow, "")
}

func NewSubmissionHandlerWithCallbackToken(
	repo *repository.SubmissionRepository,
	workflow *service.ContestStandingsService,
	callbackToken string,
) *SubmissionHandler {
	return &SubmissionHandler{
		readStore:     repo,
		workflow:      workflow,
		callbackToken: callbackToken,
	}
}

func NewSubmissionHandlerWithDeps(readStore SubmissionReadStore, workflow SubmissionWorkflow) *SubmissionHandler {
	return NewSubmissionHandlerWithDepsAndCallbackToken(readStore, workflow, "")
}

func NewSubmissionHandlerWithDepsAndCallbackToken(
	readStore SubmissionReadStore,
	workflow SubmissionWorkflow,
	callbackToken string,
) *SubmissionHandler {
	return &SubmissionHandler{
		readStore:     readStore,
		workflow:      workflow,
		callbackToken: callbackToken,
	}
}

// GetSubmissions returns submissions filtered optionally by user, problem, or contest.
func (h *SubmissionHandler) GetSubmissions(w http.ResponseWriter, r *http.Request) {
	if h.service != nil {
		params, err := submissionQueryParams(r)
		if err != nil {
			response.FromError(w, "retrieve submissions", err)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		subs, err := h.service.ListSubmissions(ctx, params)
		if err != nil {
			handleSubmissionServiceError(w, "retrieve submissions", err)
			return
		}
		response.JSON(w, http.StatusOK, subs)
		return
	}

	if h.readStore == nil {
		handleRepoError(w, "retrieve submissions", "Submission not found", repository.ErrNilDB)
		return
	}

	q := r.URL.Query()
	username := firstNonEmptyQuery(q, "user", "username")
	problem := firstNonEmptyQuery(q, "problem", "problem_code")
	contest := firstNonEmptyQuery(q, "contest", "contest_code")

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	subs, err := h.readStore.GetSubmissions(ctx, username, problem, contest)
	if err != nil {
		handleRepoError(w, "retrieve submissions", "Submission not found", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"items": subs,
	})
}

// CreateSubmission inserts a queued submission and notifies contest subscribers if contest-scoped.
func (h *SubmissionHandler) CreateSubmission(w http.ResponseWriter, r *http.Request) {
	if h.service != nil {
		h.createSubmissionWithService(w, r)
		return
	}

	if h.workflow == nil {
		handleRepoError(w, "create submission", "Submission target not found", repository.ErrNilDB)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, int64(judge.DefaultMaxSourceCodeBytes+4096))
	var req model.CreateSubmissionRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			response.Error(w, http.StatusRequestEntityTooLarge, "payload_too_large", "Submission request is too large")
			return
		}
		response.Error(w, http.StatusBadRequest, "invalid_json", "Invalid request body")
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	req.ProblemCode = strings.TrimSpace(req.ProblemCode)
	req.Language = strings.TrimSpace(req.Language)
	if req.Username == "" || req.ProblemCode == "" || strings.TrimSpace(req.SourceCode) == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "username, problem_code, and source_code are required")
		return
	}
	if len(req.SourceCode) > judge.DefaultMaxSourceCodeBytes {
		response.Error(w, http.StatusRequestEntityTooLarge, "source_too_large", "Source code exceeds the 256 KB limit")
		return
	}
	if req.Language != "" && !strings.EqualFold(req.Language, "C++") && !strings.EqualFold(req.Language, "cpp") {
		response.Error(w, http.StatusBadRequest, "unsupported_language", "Only C++17 submissions are currently supported")
		return
	}
	req.Language = "C++"

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	sub, err := h.workflow.SubmitAndMaybeBroadcast(ctx, req)
	if err != nil {
		if errors.Is(err, repository.ErrNoTestCases) {
			response.Error(w, http.StatusUnprocessableEntity, "problem_has_no_tests", "This problem cannot be submitted because it has no test cases")
			return
		}
		handleRepoError(w, "create submission", "User, problem, or contest not found", err)
		return
	}

	response.JSON(w, http.StatusCreated, sub)
}

func (h *SubmissionHandler) createSubmissionWithService(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSubmissionRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "Invalid request body")
		return
	}

	authenticatedUser := strings.TrimSpace(r.Header.Get("X-Username"))
	if authenticatedUser == "" {
		authenticatedUser = strings.TrimSpace(r.Header.Get("X-User"))
	}
	if authenticatedUser != "" {
		if req.Username != "" && !strings.EqualFold(req.Username, authenticatedUser) &&
			!strings.EqualFold(strings.TrimSpace(r.Header.Get("X-User-Role")), "admin") {
			response.Error(w, http.StatusForbidden, "forbidden", "You are not authorized to submit as another user")
			return
		}
		req.Username = authenticatedUser
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	sub, err := h.service.Submit(ctx, req)
	if err != nil {
		handleSubmissionServiceError(w, "create submission", err)
		return
	}
	response.JSON(w, http.StatusCreated, sub)
}

// GetMySubmissions returns the authenticated user's paginated submission history.
func (h *SubmissionHandler) GetMySubmissions(w http.ResponseWriter, r *http.Request) {
	if h.service == nil {
		response.Error(w, http.StatusServiceUnavailable, "service_unavailable", "Submission history is unavailable")
		return
	}
	username := strings.TrimSpace(r.Header.Get("X-Username"))
	if username == "" {
		username = strings.TrimSpace(r.Header.Get("X-User"))
	}
	if username == "" {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}

	params, err := submissionQueryParams(r)
	if err != nil {
		response.FromError(w, "retrieve submissions", err)
		return
	}
	params.Username = username

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	subs, err := h.service.ListSubmissions(ctx, params)
	if err != nil {
		handleSubmissionServiceError(w, "retrieve submissions", err)
		return
	}
	response.JSON(w, http.StatusOK, subs)
}

// GetSubmission returns one submission and its test results.
func (h *SubmissionHandler) GetSubmission(w http.ResponseWriter, r *http.Request) {
	if h.service == nil {
		response.Error(w, http.StatusServiceUnavailable, "service_unavailable", "Submission details are unavailable")
		return
	}
	submissionID, err := strconv.ParseInt(strings.TrimSpace(r.PathValue("id")), 10, 64)
	if err != nil || submissionID < 1 {
		response.Error(w, http.StatusBadRequest, "invalid_request", "submission id must be a positive integer")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	sub, err := h.service.GetSubmissionByID(ctx, submissionID)
	if err != nil {
		handleRepoError(w, "retrieve submission", "Submission not found", err)
		return
	}
	response.JSON(w, http.StatusOK, sub)
}

func submissionQueryParams(r *http.Request) (model.SubmissionQueryParams, error) {
	q := r.URL.Query()
	page, err := parsePositiveIntParam(q, []string{"page"}, 1)
	if err != nil {
		return model.SubmissionQueryParams{}, response.NewAppError(http.StatusBadRequest, "invalid_query", err.Error(), err)
	}
	limit, err := parsePositiveIntParam(q, []string{"limit"}, 20)
	if err != nil {
		return model.SubmissionQueryParams{}, response.NewAppError(http.StatusBadRequest, "invalid_query", err.Error(), err)
	}
	if limit > 100 {
		limit = 100
	}
	return model.SubmissionQueryParams{
		Username: firstNonEmptyQuery(q, "user", "username"),
		Problem:  firstNonEmptyQuery(q, "problem", "problem_code"),
		Contest:  firstNonEmptyQuery(q, "contest", "contest_code"),
		Language: strings.TrimSpace(q.Get("language")),
		Verdict:  strings.TrimSpace(q.Get("verdict")),
		Page:     page,
		Limit:    limit,
	}, nil
}

func handleSubmissionServiceError(w http.ResponseWriter, action string, err error) {
	if errors.Is(err, repository.ErrUnsupportedLanguage) {
		response.Error(w, http.StatusBadRequest, "unsupported_language", "Unsupported programming language")
		return
	}
	handleRepoError(w, action, "Submission not found", err)
}

// JudgeSubmission records a judged verdict and triggers contest score & live standings updates.
func (h *SubmissionHandler) JudgeSubmission(w http.ResponseWriter, r *http.Request) {
	if len(h.callbackToken) < judge.MinimumJudgeCallbackTokenLength {
		response.Error(w, http.StatusServiceUnavailable, "judge_callback_unconfigured", "Judge result callback is not configured")
		return
	}
	expectedAuthorization := "Bearer " + h.callbackToken
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte(expectedAuthorization)) != 1 {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Invalid judge callback credentials")
		return
	}

	idStr := strings.TrimSpace(r.PathValue("id"))
	subID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || subID < 1 {
		response.Error(w, http.StatusBadRequest, "invalid_request", "submission id must be a positive integer")
		return
	}
	if h.workflow == nil {
		handleRepoError(w, "judge submission", "Submission not found", repository.ErrNilDB)
		return
	}

	var req model.JudgeSubmissionRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "Invalid request body")
		return
	}
	req.Verdict = strings.ToUpper(strings.TrimSpace(req.Verdict))
	if !service.IsValidVerdict(req.Verdict) {
		response.Error(w, http.StatusBadRequest, "invalid_verdict", "Unsupported submission verdict")
		return
	}
	if req.PassedTestCases < 0 || req.TotalTestCases < req.PassedTestCases {
		response.Error(w, http.StatusBadRequest, "invalid_request", "passed_test_cases must be between 0 and total_test_cases")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	res, err := h.workflow.JudgeSubmission(ctx, subID, req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidVerdict) {
			response.Error(w, http.StatusBadRequest, "invalid_verdict", err.Error())
			return
		}
		handleRepoError(w, "judge submission", "Submission not found", err)
		return
	}

	response.JSON(w, http.StatusOK, res)
}

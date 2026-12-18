package service

import (
	"context"
	"net/http"
	"strings"

	"github.com/NoranAhmeddd/code-it/backend/internal/judge"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

const maxSubmissionSourceBytes = 100 * 1024

// SubmissionStore abstracts submission persistence and filtered history queries.
type SubmissionStore interface {
	GetLanguages(ctx context.Context) ([]model.ProgrammingLanguage, error)
	GetSubmissionsFiltered(ctx context.Context, params model.SubmissionQueryParams) (*model.PaginatedSubmissionsResponse, error)
	GetSubmissionByID(ctx context.Context, submissionID int64) (*model.Submission, error)
	CreateSubmission(ctx context.Context, req model.CreateSubmissionRequest) (*model.Submission, error)
}

// SubmissionBroadcastCoordinator abstracts contest-aware submission creation and judging.
type SubmissionBroadcastCoordinator interface {
	SubmitAndMaybeBroadcast(ctx context.Context, req model.CreateSubmissionRequest) (*model.Submission, error)
	JudgeSubmission(ctx context.Context, submissionID int64, req model.JudgeSubmissionRequest) (*model.JudgeSubmissionResponse, error)
}

// SubmissionService validates code submissions, persists them, dispatches them to the judge, and serves history.
type SubmissionService struct {
	store     SubmissionStore
	standings SubmissionBroadcastCoordinator
	judge     judge.Dispatcher
}

func NewSubmissionService(
	store SubmissionStore,
	standings SubmissionBroadcastCoordinator,
	dispatcher judge.Dispatcher,
) *SubmissionService {
	return &SubmissionService{
		store:     store,
		standings: standings,
		judge:     dispatcher,
	}
}

// Submit validates a code submission, stores it, and dispatches it to the judge system.
func (s *SubmissionService) Submit(ctx context.Context, req model.CreateSubmissionRequest) (*model.Submission, error) {
	if s == nil || (s.store == nil && s.standings == nil) {
		return nil, repository.ErrNilDB
	}

	req.Username = strings.TrimSpace(req.Username)
	req.ProblemCode = strings.TrimSpace(req.ProblemCode)
	req.Language = strings.TrimSpace(req.Language)

	if req.Username == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "username is required", nil)
	}
	if req.ProblemCode == "" && req.ProblemID == nil {
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "problem_id or problem_code is required", nil)
	}
	if req.ProblemID != nil && *req.ProblemID < 1 {
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "problem_id must be a positive integer", nil)
	}
	if req.Language == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "language is required", nil)
	}
	if strings.TrimSpace(req.SourceCode) == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "source_code is required", nil)
	}
	if len(req.SourceCode) > maxSubmissionSourceBytes {
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "source_code exceeds maximum allowed size of 100KB", nil)
	}

	var sub *model.Submission
	var err error
	if s.standings != nil {
		sub, err = s.standings.SubmitAndMaybeBroadcast(ctx, req)
	} else {
		sub, err = s.store.CreateSubmission(ctx, req)
	}
	if err != nil {
		return nil, err
	}

	if s.judge != nil {
		if err := s.judge.Enqueue(ctx, sub); err != nil {
			return nil, response.NewAppError(http.StatusBadGateway, "judge_dispatch_failed", "Submission stored but failed to dispatch to judge", err)
		}
	}

	return sub, nil
}

// ListSubmissions returns paginated submission history filtered by user, problem, contest, language, and verdict.
func (s *SubmissionService) ListSubmissions(ctx context.Context, params model.SubmissionQueryParams) (*model.PaginatedSubmissionsResponse, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}

	params.Username = strings.TrimSpace(params.Username)
	params.Problem = strings.TrimSpace(params.Problem)
	params.Contest = strings.TrimSpace(params.Contest)
	params.Language = strings.TrimSpace(params.Language)
	params.Verdict = strings.ToUpper(strings.TrimSpace(params.Verdict))

	if params.Verdict != "" && params.Verdict != "ALL" && !IsValidVerdict(params.Verdict) {
		return nil, response.NewAppError(http.StatusBadRequest, "invalid_query", "Invalid verdict filter", nil)
	}

	if params.Page <= 0 {
		params.Page = 1
	}
	if params.Limit <= 0 {
		params.Limit = 20
	}
	if params.Limit > 100 {
		params.Limit = 100
	}

	return s.store.GetSubmissionsFiltered(ctx, params)
}

// GetSubmissionByID retrieves a single submission and its test results.
func (s *SubmissionService) GetSubmissionByID(ctx context.Context, submissionID int64) (*model.Submission, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	if submissionID < 1 {
		return nil, response.NewAppError(http.StatusBadRequest, "invalid_request", "submission id must be a positive integer", nil)
	}
	return s.store.GetSubmissionByID(ctx, submissionID)
}

// GetLanguages returns enabled programming languages.
func (s *SubmissionService) GetLanguages(ctx context.Context) ([]model.ProgrammingLanguage, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	return s.store.GetLanguages(ctx)
}

// JudgeSubmission delegates judge verdict recording and standings updates.
func (s *SubmissionService) JudgeSubmission(ctx context.Context, submissionID int64, req model.JudgeSubmissionRequest) (*model.JudgeSubmissionResponse, error) {
	if s == nil || s.standings == nil {
		return nil, repository.ErrNilDB
	}
	return s.standings.JudgeSubmission(ctx, submissionID, req)
}

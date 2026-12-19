package service

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

var problemCodePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{2,30}$`)

// ContributionStore abstracts persistence for community problem contributions.
type ContributionStore interface {
	CreateContribution(ctx context.Context, authorUsername string, req model.ProblemContributionRequest) (*model.ProblemContribution, error)
	GetContributionByIdentifier(ctx context.Context, idOrCode string) (*model.ProblemContribution, error)
	ListContributions(ctx context.Context, params model.ContributionQueryParams) (*model.PaginatedContributionsResponse, error)
	ReviewContribution(ctx context.Context, idOrCode, newStatus string) (*model.ProblemContribution, error)
}

// ContributionService validates and coordinates community problem contributions and admin reviews.
type ContributionService struct {
	store ContributionStore
}

func NewContributionService(store ContributionStore) *ContributionService {
	return &ContributionService{store: store}
}

// IsAdminRole reports whether the caller's role is authorized to review contributions.
func IsAdminRole(role string) bool {
	return strings.EqualFold(strings.TrimSpace(role), "admin")
}

// SubmitContribution validates contribution data and stores it with pending status.
func (s *ContributionService) SubmitContribution(ctx context.Context, authorUsername string, req model.ProblemContributionRequest) (*model.ProblemContribution, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}

	author := strings.TrimSpace(authorUsername)
	if author == "" {
		return nil, response.NewAppError(http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
	}

	normalized, err := validateAndNormalizeContribution(req)
	if err != nil {
		return nil, err
	}

	return s.store.CreateContribution(ctx, author, normalized)
}

// ListContributions returns contributions visible to the caller (all for admins, own for regular users).
func (s *ContributionService) ListContributions(ctx context.Context, viewerUsername, viewerRole string, params model.ContributionQueryParams) (*model.PaginatedContributionsResponse, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}

	viewer := strings.TrimSpace(viewerUsername)
	if viewer == "" {
		return nil, response.NewAppError(http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
	}

	status := strings.ToLower(strings.TrimSpace(params.Status))
	switch status {
	case "", "all", "pending", "approved", "rejected", "draft", "archived":
		params.Status = status
	default:
		return nil, response.NewAppError(http.StatusBadRequest, "invalid_query", "Invalid status filter", nil)
	}

	params.Author = strings.TrimSpace(params.Author)
	params.Search = strings.TrimSpace(params.Search)

	if !IsAdminRole(viewerRole) {
		if params.Author != "" && !strings.EqualFold(params.Author, viewer) {
			return nil, response.NewAppError(http.StatusForbidden, "forbidden", "You can only view your own problem contributions", nil)
		}
		params.Author = viewer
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

	return s.store.ListContributions(ctx, params)
}

// GetContribution retrieves a single contribution if the caller is the author or an admin.
func (s *ContributionService) GetContribution(ctx context.Context, viewerUsername, viewerRole, idOrCode string) (*model.ProblemContribution, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}

	viewer := strings.TrimSpace(viewerUsername)
	if viewer == "" {
		return nil, response.NewAppError(http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
	}

	id := strings.TrimSpace(idOrCode)
	if id == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "invalid_request", "Contribution identifier is required", nil)
	}

	contrib, err := s.store.GetContributionByIdentifier(ctx, id)
	if err != nil {
		return nil, err
	}

	if !IsAdminRole(viewerRole) && !strings.EqualFold(contrib.Author, viewer) {
		return nil, response.NewAppError(http.StatusForbidden, "forbidden", "You are not authorized to view this contribution", nil)
	}

	return contrib, nil
}

// ReviewContribution allows an authorized admin to approve or reject a pending contribution.
func (s *ContributionService) ReviewContribution(ctx context.Context, reviewerUsername, reviewerRole, idOrCode, decision string) (*model.ProblemContribution, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}

	if strings.TrimSpace(reviewerUsername) == "" {
		return nil, response.NewAppError(http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
	}
	if !IsAdminRole(reviewerRole) {
		return nil, response.NewAppError(http.StatusForbidden, "forbidden", "Admin role is required to review problem contributions", nil)
	}

	id := strings.TrimSpace(idOrCode)
	if id == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "invalid_request", "Contribution identifier is required", nil)
	}

	var targetStatus string
	switch strings.ToLower(strings.TrimSpace(decision)) {
	case "approve", "approved":
		targetStatus = "approved"
	case "reject", "rejected":
		targetStatus = "rejected"
	default:
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "Review decision must be 'approved' or 'rejected'", nil)
	}

	return s.store.ReviewContribution(ctx, id, targetStatus)
}

func validateAndNormalizeContribution(req model.ProblemContributionRequest) (model.ProblemContributionRequest, error) {
	req.ProblemCode = strings.TrimSpace(req.ProblemCode)
	req.Title = strings.TrimSpace(req.Title)
	req.Statement = strings.TrimSpace(req.Statement)
	req.InputFormat = strings.TrimSpace(req.InputFormat)
	req.OutputFormat = strings.TrimSpace(req.OutputFormat)
	req.Constraints = strings.TrimSpace(req.Constraints)
	req.TargetDivision = strings.TrimSpace(req.TargetDivision)

	if req.ProblemCode != "" && !problemCodePattern.MatchString(req.ProblemCode) {
		return req, response.NewAppError(http.StatusBadRequest, "validation_error", "problem_code must be 2-30 characters of letters, digits, '-' or '_'", nil)
	}

	titleLen := utf8.RuneCountInString(req.Title)
	if titleLen < 3 || titleLen > 255 {
		return req, response.NewAppError(http.StatusBadRequest, "validation_error", "title must be between 3 and 255 characters", nil)
	}

	stmtLen := utf8.RuneCountInString(req.Statement)
	if stmtLen == 0 || stmtLen > 50000 {
		return req, response.NewAppError(http.StatusBadRequest, "validation_error", "statement is required and must not exceed 50000 characters", nil)
	}

	if req.DifficultyRating != nil {
		if *req.DifficultyRating < 800 || *req.DifficultyRating > 3500 {
			return req, response.NewAppError(http.StatusBadRequest, "validation_error", "difficulty_rating must be between 800 and 3500", nil)
		}
	}

	if utf8.RuneCountInString(req.TargetDivision) > 30 {
		return req, response.NewAppError(http.StatusBadRequest, "validation_error", "target_division must not exceed 30 characters", nil)
	}

	if req.TimeLimitMS == 0 {
		req.TimeLimitMS = 2000
	} else if req.TimeLimitMS < 100 || req.TimeLimitMS > 30000 {
		return req, response.NewAppError(http.StatusBadRequest, "validation_error", "time_limit_ms must be between 100 and 30000", nil)
	}

	if req.MemoryLimitMB == 0 {
		req.MemoryLimitMB = 256
	} else if req.MemoryLimitMB < 16 || req.MemoryLimitMB > 2048 {
		return req, response.NewAppError(http.StatusBadRequest, "validation_error", "memory_limit_mb must be between 16 and 2048", nil)
	}

	if len(req.Tags) > 10 {
		return req, response.NewAppError(http.StatusBadRequest, "validation_error", "at most 10 tags are allowed", nil)
	}
	cleanTags := make([]string, 0, len(req.Tags))
	seenTags := make(map[string]struct{})
	for _, t := range req.Tags {
		clean := strings.TrimSpace(t)
		if clean == "" {
			continue
		}
		if utf8.RuneCountInString(clean) > 50 {
			return req, response.NewAppError(http.StatusBadRequest, "validation_error", "each tag must not exceed 50 characters", nil)
		}
		lower := strings.ToLower(clean)
		if _, exists := seenTags[lower]; exists {
			continue
		}
		seenTags[lower] = struct{}{}
		cleanTags = append(cleanTags, clean)
	}
	req.Tags = cleanTags

	if len(req.Examples) > 10 {
		return req, response.NewAppError(http.StatusBadRequest, "validation_error", "at most 10 examples are allowed", nil)
	}
	for i := range req.Examples {
		req.Examples[i].InputData = strings.TrimSpace(req.Examples[i].InputData)
		req.Examples[i].ExpectedOutput = strings.TrimSpace(req.Examples[i].ExpectedOutput)
		if req.Examples[i].InputData == "" || req.Examples[i].ExpectedOutput == "" {
			return req, response.NewAppError(http.StatusBadRequest, "validation_error", "each example must include both input_data and expected_output", nil)
		}
	}

	return req, nil
}

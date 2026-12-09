package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

// ProblemStore defines the database operations needed by ProblemHandler.
type ProblemStore interface {
	GetProblems(ctx context.Context, params model.ProblemQueryParams) (*model.PaginatedProblemsResponse, error)
	GetProblemByIdentifier(ctx context.Context, identifier string) (*model.Problem, error)
	GetProblemUserStatus(ctx context.Context, problemID int64, username string) (*string, error)
	GetAllTags(ctx context.Context) ([]repository.TagSummary, error)
}

type ProblemHandler struct {
	store ProblemStore
}

func NewProblemHandler(repo *repository.ProblemRepository) *ProblemHandler {
	return &ProblemHandler{store: repo}
}

func NewProblemHandlerWithStore(store ProblemStore) *ProblemHandler {
	return &ProblemHandler{store: store}
}

func parseProblemQueryParams(r *http.Request) (model.ProblemQueryParams, error) {
	q := r.URL.Query()

	page, err := parsePositiveIntParam(q, []string{"page"}, 1)
	if err != nil {
		return model.ProblemQueryParams{}, err
	}
	limit, err := parsePositiveIntParam(q, []string{"limit", "page_size"}, 20)
	if err != nil {
		return model.ProblemQueryParams{}, err
	}
	if limit > 100 {
		limit = 100
	}

	minRating, err := parseOptionalIntParam(q, "min_rating")
	if err != nil {
		return model.ProblemQueryParams{}, err
	}
	maxRating, err := parseOptionalIntParam(q, "max_rating")
	if err != nil {
		return model.ProblemQueryParams{}, err
	}
	if minRating != nil && maxRating != nil && *minRating > *maxRating {
		return model.ProblemQueryParams{}, response.NewAppError(
			http.StatusBadRequest,
			"invalid_query",
			"min_rating cannot be greater than max_rating",
			nil,
		)
	}

	viewer := firstNonEmptyQuery(q, "user", "username")
	if viewer == "" {
		viewer = strings.TrimSpace(r.Header.Get("X-Username"))
	}

	params := model.ProblemQueryParams{
		Page:       page,
		Limit:      limit,
		Search:     firstNonEmptyQuery(q, "search", "q"),
		Difficulty: strings.ToLower(strings.TrimSpace(q.Get("difficulty"))),
		MinRating:  minRating,
		MaxRating:  maxRating,
		Tags:       parseMultiValueParam(q, "tags", "tag"),
		Division:   strings.TrimSpace(q.Get("division")),
		Status:     strings.ToLower(strings.TrimSpace(q.Get("status"))),
		UserStatus: strings.ToLower(firstNonEmptyQuery(q, "user_status", "solve_status")),
		Username:   viewer,
		Sort:       strings.ToLower(strings.TrimSpace(q.Get("sort"))),
		Order:      strings.ToLower(strings.TrimSpace(q.Get("order"))),
	}

	switch params.Status {
	case "", "approved", "pending", "draft", "rejected", "archived", "all":
	default:
		return model.ProblemQueryParams{}, response.NewAppError(
			http.StatusBadRequest,
			"invalid_query",
			"Invalid status filter",
			nil,
		)
	}

	switch params.Difficulty {
	case "", "all", "easy", "medium", "hard":
	default:
		return model.ProblemQueryParams{}, response.NewAppError(
			http.StatusBadRequest,
			"invalid_query",
			"Invalid difficulty filter; expected all, easy, medium, or hard",
			nil,
		)
	}

	switch params.UserStatus {
	case "", "all":
	case "solved", "attempted", "unattempted", "unsolved":
		if params.Username == "" {
			return model.ProblemQueryParams{}, response.NewAppError(
				http.StatusBadRequest,
				"invalid_query",
				"user query parameter is required when filtering by user_status",
				nil,
			)
		}
	default:
		return model.ProblemQueryParams{}, response.NewAppError(
			http.StatusBadRequest,
			"invalid_query",
			"Invalid user_status filter; expected solved, attempted, unattempted, or unsolved",
			nil,
		)
	}

	switch params.Sort {
	case "", "code", "id", "problem_code", "rating", "difficulty", "title",
		"accepted", "solved", "submissions", "acceptance", "newest", "created_at":
	default:
		return model.ProblemQueryParams{}, response.NewAppError(
			http.StatusBadRequest,
			"invalid_query",
			"Invalid sort field",
			nil,
		)
	}

	switch params.Order {
	case "", "asc", "desc":
	default:
		return model.ProblemQueryParams{}, response.NewAppError(
			http.StatusBadRequest,
			"invalid_query",
			"Invalid sort order; expected asc or desc",
			nil,
		)
	}

	return params, nil
}

// GetAllProblems serves paginated, searchable, filterable, and sortable problemset data.
func (h *ProblemHandler) GetAllProblems(w http.ResponseWriter, r *http.Request) {
	params, err := parseProblemQueryParams(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_query", err.Error())
		return
	}

	if h.store == nil {
		handleRepoError(w, "retrieve problems", "Problem not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	result, err := h.store.GetProblems(ctx, params)
	if err != nil {
		handleRepoError(w, "retrieve problems", "Problem not found", err)
		return
	}

	response.JSON(w, http.StatusOK, result)
}

// GetProblem retrieves a single problem by numeric ID, problem code, or slug.
func (h *ProblemHandler) GetProblem(w http.ResponseWriter, r *http.Request) {
	idOrCode := strings.TrimSpace(r.PathValue("id"))
	if idOrCode == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Problem identifier is required")
		return
	}

	if h.store == nil {
		handleRepoError(w, "retrieve problem", "Problem not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	problem, err := h.store.GetProblemByIdentifier(ctx, idOrCode)
	if err != nil {
		handleRepoError(w, "retrieve problem", "Problem not found", err)
		return
	}

	viewer := firstNonEmptyQuery(r.URL.Query(), "user", "username")
	if viewer == "" {
		viewer = strings.TrimSpace(r.Header.Get("X-Username"))
	}
	if viewer != "" {
		status, err := h.store.GetProblemUserStatus(ctx, problem.ProblemID, viewer)
		if err != nil {
			handleRepoError(w, "retrieve problem user status", "Problem not found", err)
			return
		}
		problem.UserStatus = status
	}

	response.JSON(w, http.StatusOK, problem)
}

// GetTags returns all problem tags and their approved problem counts.
func (h *ProblemHandler) GetTags(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		handleRepoError(w, "retrieve tags", "Tags not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	tags, err := h.store.GetAllTags(ctx)
	if err != nil {
		handleRepoError(w, "retrieve tags", "Tags not found", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"items": tags,
	})
}

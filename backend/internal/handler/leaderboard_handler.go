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

// LeaderboardStore defines the database operations needed by LeaderboardHandler.
type LeaderboardStore interface {
	GetLeaderboard(ctx context.Context, params model.LeaderboardQueryParams) (*model.PaginatedLeaderboardResponse, error)
	GetUserRatingHistory(ctx context.Context, username string) (*model.UserRatingInfoResponse, error)
}

type LeaderboardHandler struct {
	store LeaderboardStore
}

func NewLeaderboardHandler(repo *repository.UserRepository) *LeaderboardHandler {
	return &LeaderboardHandler{store: repo}
}

func NewLeaderboardHandlerWithStore(store LeaderboardStore) *LeaderboardHandler {
	return &LeaderboardHandler{store: store}
}

func parseLeaderboardQueryParams(r *http.Request) (model.LeaderboardQueryParams, error) {
	q := r.URL.Query()

	page, err := parsePositiveIntParam(q, []string{"page"}, 1)
	if err != nil {
		return model.LeaderboardQueryParams{}, err
	}
	limit, err := parsePositiveIntParam(q, []string{"limit", "page_size"}, 20)
	if err != nil {
		return model.LeaderboardQueryParams{}, err
	}
	if limit > 100 {
		limit = 100
	}

	minRating, err := parseOptionalIntParam(q, "min_rating")
	if err != nil {
		return model.LeaderboardQueryParams{}, err
	}
	maxRating, err := parseOptionalIntParam(q, "max_rating")
	if err != nil {
		return model.LeaderboardQueryParams{}, err
	}
	if minRating != nil && maxRating != nil && *minRating > *maxRating {
		return model.LeaderboardQueryParams{}, response.NewAppError(
			http.StatusBadRequest,
			"invalid_query",
			"min_rating cannot be greater than max_rating",
			nil,
		)
	}

	includeInactive, err := parseOptionalBoolParam(q, "include_inactive")
	if err != nil {
		return model.LeaderboardQueryParams{}, err
	}

	rankTier := strings.ToLower(firstNonEmptyQuery(q, "rank_tier", "tier"))
	normalizedTier := strings.ReplaceAll(strings.ReplaceAll(rankTier, "_", " "), "-", " ")
	switch normalizedTier {
	case "", "all", "newbie", "pupil", "specialist", "expert",
		"candidate master", "cm", "master", "international master", "im",
		"grandmaster", "gm", "international grandmaster", "igm",
		"legendary grandmaster", "lgm":
	default:
		return model.LeaderboardQueryParams{}, response.NewAppError(
			http.StatusBadRequest,
			"invalid_query",
			"Invalid rank_tier filter",
			nil,
		)
	}

	sortField := strings.ToLower(strings.TrimSpace(q.Get("sort")))
	switch sortField {
	case "", "rating", "rank", "max_rating", "rating_change", "change",
		"problems_solved", "solved", "contests", "contests_participated",
		"contribution", "username":
	default:
		return model.LeaderboardQueryParams{}, response.NewAppError(
			http.StatusBadRequest,
			"invalid_query",
			"Invalid sort field",
			nil,
		)
	}

	orderDir := strings.ToLower(strings.TrimSpace(q.Get("order")))
	switch orderDir {
	case "", "asc", "desc":
	default:
		return model.LeaderboardQueryParams{}, response.NewAppError(
			http.StatusBadRequest,
			"invalid_query",
			"Invalid sort order; expected asc or desc",
			nil,
		)
	}

	return model.LeaderboardQueryParams{
		Page:            page,
		Limit:           limit,
		Search:          firstNonEmptyQuery(q, "search", "q"),
		Country:         strings.TrimSpace(q.Get("country")),
		MinRating:       minRating,
		MaxRating:       maxRating,
		RankTier:        rankTier,
		Sort:            sortField,
		Order:           orderDir,
		IncludeInactive: includeInactive,
	}, nil
}

// GetLeaderboard serves paginated global user rankings, filters, and rating changes.
func (h *LeaderboardHandler) GetLeaderboard(w http.ResponseWriter, r *http.Request) {
	params, err := parseLeaderboardQueryParams(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_query", err.Error())
		return
	}

	if h.store == nil {
		handleRepoError(w, "retrieve leaderboard", "Leaderboard not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	result, err := h.store.GetLeaderboard(ctx, params)
	if err != nil {
		handleRepoError(w, "retrieve leaderboard", "Leaderboard not found", err)
		return
	}

	response.JSON(w, http.StatusOK, result)
}

// GetUserRatingHistory serves a specific user's global rank summary and contest rating changes.
func (h *LeaderboardHandler) GetUserRatingHistory(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.PathValue("username"))
	if username == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Username is required")
		return
	}

	if h.store == nil {
		handleRepoError(w, "retrieve user rating history", "User not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	result, err := h.store.GetUserRatingHistory(ctx, username)
	if err != nil {
		handleRepoError(w, "retrieve user rating history", "User not found", err)
		return
	}

	response.JSON(w, http.StatusOK, result)
}

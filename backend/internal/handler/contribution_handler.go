package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// ContributionCoordinator abstracts problem contribution workflows for ContributionHandler.
type ContributionCoordinator interface {
	SubmitContribution(ctx context.Context, authorUsername string, req model.ProblemContributionRequest) (*model.ProblemContribution, error)
	ListContributions(ctx context.Context, viewerUsername, viewerRole string, params model.ContributionQueryParams) (*model.PaginatedContributionsResponse, error)
	GetContribution(ctx context.Context, viewerUsername, viewerRole, idOrCode string) (*model.ProblemContribution, error)
	ReviewContribution(ctx context.Context, reviewerUsername, reviewerRole, idOrCode, decision string) (*model.ProblemContribution, error)
}

// ContributionHandler handles community problem contribution and admin review endpoints using Gin.
type ContributionHandler struct {
	contributions ContributionCoordinator
}

func NewContributionHandler(contributions ContributionCoordinator) *ContributionHandler {
	return &ContributionHandler{contributions: contributions}
}

// SubmitContribution allows an authenticated user to submit a new problem contribution (stored as pending).
func (h *ContributionHandler) SubmitContribution(c *gin.Context) {
	author := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if author == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}

	var req model.ProblemContributionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginError(c, http.StatusBadRequest, "invalid_request", "Invalid JSON request body")
		return
	}

	if h.contributions == nil {
		handleGinRepoError(c, "submit problem contribution", "User not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	created, err := h.contributions.SubmitContribution(ctx, author, req)
	if err != nil {
		handleContributionError(c, "submit problem contribution", "Author user not found", err)
		return
	}

	c.JSON(http.StatusCreated, created)
}

// ListContributions lists problem contributions (all for admins, own contributions for regular users).
func (h *ContributionHandler) ListContributions(c *gin.Context) {
	viewer := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if viewer == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	role := strings.TrimSpace(c.GetString(middleware.ContextRoleKey))

	params, ok := parseContributionQueryParams(c)
	if !ok {
		return
	}

	if h.contributions == nil {
		handleGinRepoError(c, "list problem contributions", "Contributions not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	res, err := h.contributions.ListContributions(ctx, viewer, role, params)
	if err != nil {
		handleContributionError(c, "list problem contributions", "Contributions not found", err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ListPendingContributions lists pending problem contributions for admin review.
func (h *ContributionHandler) ListPendingContributions(c *gin.Context) {
	viewer := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if viewer == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	role := strings.TrimSpace(c.GetString(middleware.ContextRoleKey))
	if !service.IsAdminRole(role) {
		ginError(c, http.StatusForbidden, "forbidden", "Admin role is required to review pending contributions")
		return
	}

	params, ok := parseContributionQueryParams(c)
	if !ok {
		return
	}
	params.Status = "pending"

	if h.contributions == nil {
		handleGinRepoError(c, "list pending contributions", "Contributions not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	res, err := h.contributions.ListContributions(ctx, viewer, role, params)
	if err != nil {
		handleContributionError(c, "list pending contributions", "Contributions not found", err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetContribution retrieves a single contribution by ID, code, or slug for tracking/review.
func (h *ContributionHandler) GetContribution(c *gin.Context) {
	viewer := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if viewer == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	role := strings.TrimSpace(c.GetString(middleware.ContextRoleKey))

	idOrCode := strings.TrimSpace(c.Param("id"))
	if idOrCode == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Contribution identifier is required")
		return
	}

	if h.contributions == nil {
		handleGinRepoError(c, "retrieve problem contribution", "Contribution not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	contrib, err := h.contributions.GetContribution(ctx, viewer, role, idOrCode)
	if err != nil {
		handleContributionError(c, "retrieve problem contribution", "Contribution not found", err)
		return
	}

	c.JSON(http.StatusOK, contrib)
}

// ApproveContribution approves a pending problem contribution (admin only).
func (h *ContributionHandler) ApproveContribution(c *gin.Context) {
	h.reviewWithDecision(c, "approved")
}

// RejectContribution rejects a pending problem contribution (admin only).
func (h *ContributionHandler) RejectContribution(c *gin.Context) {
	h.reviewWithDecision(c, "rejected")
}

// ReviewContribution approves or rejects a pending problem contribution based on request payload (admin only).
func (h *ContributionHandler) ReviewContribution(c *gin.Context) {
	var req model.ReviewContributionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginError(c, http.StatusBadRequest, "invalid_request", "Invalid JSON request body")
		return
	}
	decision := strings.TrimSpace(req.Decision)
	if decision == "" {
		decision = strings.TrimSpace(req.Status)
	}
	h.reviewWithDecision(c, decision)
}

func (h *ContributionHandler) reviewWithDecision(c *gin.Context, decision string) {
	reviewer := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if reviewer == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	role := strings.TrimSpace(c.GetString(middleware.ContextRoleKey))
	if !service.IsAdminRole(role) {
		ginError(c, http.StatusForbidden, "forbidden", "Admin role is required to review problem contributions")
		return
	}

	idOrCode := strings.TrimSpace(c.Param("id"))
	if idOrCode == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Contribution identifier is required")
		return
	}

	if h.contributions == nil {
		handleGinRepoError(c, "review problem contribution", "Contribution not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	updated, err := h.contributions.ReviewContribution(ctx, reviewer, role, idOrCode, decision)
	if err != nil {
		handleContributionError(c, "review problem contribution", "Contribution not found", err)
		return
	}

	c.JSON(http.StatusOK, updated)
}

func parseContributionQueryParams(c *gin.Context) (model.ContributionQueryParams, bool) {
	page := 1
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			ginError(c, http.StatusBadRequest, "invalid_query", `parameter "page" must be a positive integer`)
			return model.ContributionQueryParams{}, false
		}
		page = v
	}

	limit := 20
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			ginError(c, http.StatusBadRequest, "invalid_query", `parameter "limit" must be a positive integer`)
			return model.ContributionQueryParams{}, false
		}
		limit = v
		if limit > 100 {
			limit = 100
		}
	}

	return model.ContributionQueryParams{
		Page:   page,
		Limit:  limit,
		Status: strings.TrimSpace(c.Query("status")),
		Author: strings.TrimSpace(c.Query("author")),
		Search: strings.TrimSpace(c.Query("search")),
	}, true
}

func handleContributionError(c *gin.Context, action, notFoundMsg string, err error) {
	switch {
	case errors.Is(err, repository.ErrAuthorNotFound):
		ginError(c, http.StatusNotFound, "not_found", "Author user not found")
	case errors.Is(err, repository.ErrContributionAlreadyReviewed):
		ginError(c, http.StatusConflict, "already_reviewed", err.Error())
	case errors.Is(err, repository.ErrDuplicateProblemCode):
		ginError(c, http.StatusConflict, "duplicate_problem_code", err.Error())
	default:
		handleGinRepoError(c, action, notFoundMsg, err)
	}
}

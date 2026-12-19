package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/gin-gonic/gin"
)

// ContestRatingCoordinator abstracts contest Elo rating calculation and retrieval.
type ContestRatingCoordinator interface {
	FinalizeContestRatings(ctx context.Context, idOrCode string) (*model.ContestRatingResult, error)
	GetContestRatings(ctx context.Context, idOrCode string) (*model.ContestRatingResult, error)
}

// RatingHandler handles contest Elo rating endpoints using Gin.
type RatingHandler struct {
	ratings ContestRatingCoordinator
}

func NewRatingHandler(ratings ContestRatingCoordinator) *RatingHandler {
	return &RatingHandler{ratings: ratings}
}

// GetContestRatings returns stored Elo rating updates for a contest.
func (h *RatingHandler) GetContestRatings(c *gin.Context) {
	idOrCode := strings.TrimSpace(c.Param("id"))
	if idOrCode == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Contest identifier is required")
		return
	}
	if h.ratings == nil {
		handleGinRepoError(c, "retrieve contest ratings", "Contest not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	res, err := h.ratings.GetContestRatings(ctx, idOrCode)
	if err != nil {
		handleGinRepoError(c, "retrieve contest ratings", "Contest not found", err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// FinalizeContestRatings calculates and persists Elo rating updates for a contest.
func (h *RatingHandler) FinalizeContestRatings(c *gin.Context) {
	role := strings.TrimSpace(c.GetString(middleware.ContextRoleKey))
	if !strings.EqualFold(role, "admin") && !strings.EqualFold(role, "problem setter") {
		ginError(c, http.StatusForbidden, "forbidden", "Admin or Problem Setter role is required to finalize contest ratings")
		return
	}

	idOrCode := strings.TrimSpace(c.Param("id"))
	if idOrCode == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Contest identifier is required")
		return
	}
	if h.ratings == nil {
		handleGinRepoError(c, "finalize contest ratings", "Contest not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	res, err := h.ratings.FinalizeContestRatings(ctx, idOrCode)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrContestAlreadyRated):
			ginError(c, http.StatusConflict, "already_rated", err.Error())
		case errors.Is(err, repository.ErrContestNotRated):
			ginError(c, http.StatusBadRequest, "contest_not_rated", err.Error())
		case errors.Is(err, repository.ErrStandingsNotReady):
			ginError(c, http.StatusBadRequest, "standings_not_ready", err.Error())
		default:
			handleGinRepoError(c, "finalize contest ratings", "Contest not found", err)
		}
		return
	}

	c.JSON(http.StatusOK, res)
}

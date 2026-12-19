package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/gin-gonic/gin"
)

// UserStatsProvider abstracts user statistics and activity retrieval.
type UserStatsProvider interface {
	GetUserStats(ctx context.Context, username string) (*model.UserStatsResponse, error)
	GetUserActivity(ctx context.Context, username string, days int) (*model.UserActivityResponse, error)
}

// StatsHandler handles user statistics, activity history, and dashboard stats using Gin.
type StatsHandler struct {
	stats UserStatsProvider
}

func NewStatsHandler(stats UserStatsProvider) *StatsHandler {
	return &StatsHandler{stats: stats}
}

// GetUserStats returns aggregated statistics for the :username route parameter.
func (h *StatsHandler) GetUserStats(c *gin.Context) {
	username := strings.TrimSpace(c.Param("username"))
	if username == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Username is required")
		return
	}
	h.getStatsForUser(c, username)
}

// GetDashboardStats returns aggregated statistics for the authenticated user's dashboard.
func (h *StatsHandler) GetDashboardStats(c *gin.Context) {
	username := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if username == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	h.getStatsForUser(c, username)
}

func (h *StatsHandler) getStatsForUser(c *gin.Context, username string) {
	if h.stats == nil {
		handleGinRepoError(c, "retrieve user statistics", "User not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	res, err := h.stats.GetUserStats(ctx, username)
	if err != nil {
		handleGinRepoError(c, "retrieve user statistics", "User not found", err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetUserActivity returns daily activity history, streaks, and recent submissions.
func (h *StatsHandler) GetUserActivity(c *gin.Context) {
	username := strings.TrimSpace(c.Param("username"))
	if username == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Username is required")
		return
	}

	days := 365
	if rawDays := strings.TrimSpace(c.Query("days")); rawDays != "" {
		parsed, err := strconv.Atoi(rawDays)
		if err != nil || parsed < 1 || parsed > 3650 {
			ginError(c, http.StatusBadRequest, "invalid_query", "days must be an integer between 1 and 3650")
			return
		}
		days = parsed
	}

	if h.stats == nil {
		handleGinRepoError(c, "retrieve user activity", "User not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	res, err := h.stats.GetUserActivity(ctx, username, days)
	if err != nil {
		handleGinRepoError(c, "retrieve user activity", "User not found", err)
		return
	}

	c.JSON(http.StatusOK, res)
}

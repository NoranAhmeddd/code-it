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

// FriendshipCoordinator abstracts friend relationship operations for FriendshipHandler.
type FriendshipCoordinator interface {
	SendFriendRequest(ctx context.Context, requester, target string) (*model.FriendRequestItem, error)
	AcceptFriendRequest(ctx context.Context, actor, requester string) (*model.FriendRequestItem, error)
	RejectFriendRequest(ctx context.Context, actor, requester string) (*model.FriendRequestItem, error)
	CancelFriendRequest(ctx context.Context, actor, target string) error
	RemoveFriend(ctx context.Context, actor, friend string) error
	GetFriends(ctx context.Context, username string) ([]model.FriendUser, error)
	GetFriendRequests(ctx context.Context, username string) (*model.FriendRequestsResponse, error)
}

// FriendshipHandler handles user relationship endpoints using Gin.
type FriendshipHandler struct {
	friends FriendshipCoordinator
}

func NewFriendshipHandler(friends FriendshipCoordinator) *FriendshipHandler {
	return &FriendshipHandler{friends: friends}
}

// SendFriendRequest sends a pending friend request from the authenticated user to target_username.
func (h *FriendshipHandler) SendFriendRequest(c *gin.Context) {
	actor := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if actor == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}

	var req model.SendFriendRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		ginError(c, http.StatusBadRequest, "invalid_request", "Invalid JSON request body")
		return
	}
	req.TargetUsername = strings.TrimSpace(req.TargetUsername)
	if req.TargetUsername == "" {
		ginError(c, http.StatusBadRequest, "validation_error", "target_username is required")
		return
	}

	if h.friends == nil {
		handleGinRepoError(c, "send friend request", "User not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	item, err := h.friends.SendFriendRequest(ctx, actor, req.TargetUsername)
	if err != nil {
		handleFriendshipError(c, "send friend request", err)
		return
	}

	c.JSON(http.StatusCreated, item)
}

// AcceptFriendRequest accepts an incoming pending friend request from :username.
func (h *FriendshipHandler) AcceptFriendRequest(c *gin.Context) {
	actor := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if actor == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	requester := strings.TrimSpace(c.Param("username"))
	if requester == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Requester username is required")
		return
	}
	if h.friends == nil {
		handleGinRepoError(c, "accept friend request", "Friend request not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	item, err := h.friends.AcceptFriendRequest(ctx, actor, requester)
	if err != nil {
		handleFriendshipError(c, "accept friend request", err)
		return
	}

	c.JSON(http.StatusOK, item)
}

// RejectFriendRequest rejects an incoming pending friend request from :username.
func (h *FriendshipHandler) RejectFriendRequest(c *gin.Context) {
	actor := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if actor == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	requester := strings.TrimSpace(c.Param("username"))
	if requester == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Requester username is required")
		return
	}
	if h.friends == nil {
		handleGinRepoError(c, "reject friend request", "Friend request not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	item, err := h.friends.RejectFriendRequest(ctx, actor, requester)
	if err != nil {
		handleFriendshipError(c, "reject friend request", err)
		return
	}

	c.JSON(http.StatusOK, item)
}

// CancelFriendRequest cancels an outgoing pending friend request sent to :username.
func (h *FriendshipHandler) CancelFriendRequest(c *gin.Context) {
	actor := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if actor == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	target := strings.TrimSpace(c.Param("username"))
	if target == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Target username is required")
		return
	}
	if h.friends == nil {
		handleGinRepoError(c, "cancel friend request", "Friend request not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if err := h.friends.CancelFriendRequest(ctx, actor, target); err != nil {
		handleFriendshipError(c, "cancel friend request", err)
		return
	}

	c.JSON(http.StatusOK, map[string]any{
		"success": true,
		"status":  "cancelled",
		"target":  target,
	})
}

// RemoveFriend removes an existing accepted friendship with :username.
func (h *FriendshipHandler) RemoveFriend(c *gin.Context) {
	actor := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if actor == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	friend := strings.TrimSpace(c.Param("username"))
	if friend == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Friend username is required")
		return
	}
	if h.friends == nil {
		handleGinRepoError(c, "remove friend", "Friendship not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if err := h.friends.RemoveFriend(ctx, actor, friend); err != nil {
		handleFriendshipError(c, "remove friend", err)
		return
	}

	c.JSON(http.StatusOK, map[string]any{
		"success": true,
		"removed": friend,
	})
}

// GetMyFriends returns the authenticated user's friends list.
func (h *FriendshipHandler) GetMyFriends(c *gin.Context) {
	actor := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if actor == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	h.getFriendsForUser(c, actor)
}

// GetUserFriends returns the friends list for :username.
func (h *FriendshipHandler) GetUserFriends(c *gin.Context) {
	username := strings.TrimSpace(c.Param("username"))
	if username == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Username is required")
		return
	}
	h.getFriendsForUser(c, username)
}

func (h *FriendshipHandler) getFriendsForUser(c *gin.Context, username string) {
	if h.friends == nil {
		handleGinRepoError(c, "retrieve friends", "User not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	friends, err := h.friends.GetFriends(ctx, username)
	if err != nil {
		handleFriendshipError(c, "retrieve friends", err)
		return
	}

	c.JSON(http.StatusOK, map[string]any{
		"username": username,
		"friends":  friends,
	})
}

// GetMyFriendRequests returns incoming and outgoing pending friend requests for the authenticated user.
func (h *FriendshipHandler) GetMyFriendRequests(c *gin.Context) {
	actor := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if actor == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	h.getRequestsForUser(c, actor)
}

// GetUserFriendRequests returns incoming and outgoing pending friend requests for :username (owner/admin only).
func (h *FriendshipHandler) GetUserFriendRequests(c *gin.Context) {
	username := strings.TrimSpace(c.Param("username"))
	if username == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Username is required")
		return
	}
	h.getRequestsForUser(c, username)
}

func (h *FriendshipHandler) getRequestsForUser(c *gin.Context, username string) {
	if h.friends == nil {
		handleGinRepoError(c, "retrieve friend requests", "User not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	reqs, err := h.friends.GetFriendRequests(ctx, username)
	if err != nil {
		handleFriendshipError(c, "retrieve friend requests", err)
		return
	}

	c.JSON(http.StatusOK, reqs)
}

func handleFriendshipError(c *gin.Context, action string, err error) {
	switch {
	case errors.Is(err, repository.ErrSelfFriendRequest):
		ginError(c, http.StatusBadRequest, "invalid_request", err.Error())
	case errors.Is(err, repository.ErrDuplicateFriendRequest):
		ginError(c, http.StatusConflict, "duplicate_request", err.Error())
	case errors.Is(err, repository.ErrAlreadyFriends):
		ginError(c, http.StatusConflict, "already_friends", err.Error())
	case errors.Is(err, repository.ErrInvalidFriendshipState):
		ginError(c, http.StatusConflict, "invalid_state", err.Error())
	case errors.Is(err, repository.ErrUserBlocked):
		ginError(c, http.StatusForbidden, "blocked", err.Error())
	case errors.Is(err, repository.ErrFriendshipNotFound):
		ginError(c, http.StatusNotFound, "not_found", err.Error())
	default:
		handleGinRepoError(c, action, "User or friendship not found", err)
	}
}

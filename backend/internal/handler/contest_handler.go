package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
	"github.com/NoranAhmeddd/code-it/backend/internal/service"
	"github.com/NoranAhmeddd/code-it/backend/internal/ws"
)

// ContestStore abstracts contest repository reads and mutations for ContestHandler.
type ContestStore interface {
	GetContests(ctx context.Context, username string, includeAll bool) ([]model.Contest, error)
	GetContestDetail(ctx context.Context, idOrCode, username string) (*model.ContestDetailResponse, error)
	GetParticipants(ctx context.Context, idOrCode string) ([]model.ContestParticipant, error)
	GetContestAccessInfo(ctx context.Context, idOrCode string, userID int64) (*repository.ContestAccessInfo, error)
	RegisterParticipant(ctx context.Context, idOrCode, username string) error
	UnregisterParticipant(ctx context.Context, idOrCode, username string) error
}

// WSTicketService issues and consumes short-lived, single-use WebSocket tickets.
type WSTicketService interface {
	IssueTicket(userID int64) (string, error)
	ConsumeTicket(ticket string) (int64, error)
	TTLSeconds() int
}

// StandingsCoordinator abstracts scoring, standings retrieval, and WS room broadcasting.
type StandingsCoordinator interface {
	GetStandings(ctx context.Context, idOrCode string) (*model.ContestStandingsResponse, error)
	ResolveRoom(ctx context.Context, idOrCode string) (string, *model.ContestStandingsResponse, error)
	RecalculateAndBroadcast(ctx context.Context, idOrCode string, triggeredBySubmissionID *int64) (*model.ContestStandingsResponse, error)
}

type ContestHandler struct {
	store         ContestStore
	standings     StandingsCoordinator
	hub           *ws.StandingsHub
	allowedOrigin string
	tokens        middleware.TokenVerifier
	tickets       WSTicketService
	users         middleware.AuthUserLookup
}

func NewContestHandler(
	repo *repository.ContestRepository,
	standings *service.ContestStandingsService,
	hub *ws.StandingsHub,
	allowedOrigin string,
) *ContestHandler {
	return &ContestHandler{
		store:         repo,
		standings:     standings,
		hub:           hub,
		allowedOrigin: allowedOrigin,
	}
}

func NewContestHandlerWithDeps(
	store ContestStore,
	standings StandingsCoordinator,
	hub *ws.StandingsHub,
	allowedOrigin string,
) *ContestHandler {
	return &ContestHandler{
		store:         store,
		standings:     standings,
		hub:           hub,
		allowedOrigin: allowedOrigin,
	}
}

// WithWSAuth configures JWT/ticket authentication and user lookup for WebSocket endpoints.
func (h *ContestHandler) WithWSAuth(
	tokens middleware.TokenVerifier,
	tickets WSTicketService,
	users middleware.AuthUserLookup,
) *ContestHandler {
	h.tokens = tokens
	h.tickets = tickets
	h.users = users
	return h
}

// GetContests lists approved contests (or all with include_all=true).
func (h *ContestHandler) GetContests(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		handleRepoError(w, "retrieve contests", "Contest not found", repository.ErrNilDB)
		return
	}
	includeAll, err := parseOptionalBoolParam(r.URL.Query(), "include_all")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_query", err.Error())
		return
	}
	viewer := firstNonEmptyQuery(r.URL.Query(), "user", "username")

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	contests, err := h.store.GetContests(ctx, viewer, includeAll)
	if err != nil {
		handleRepoError(w, "retrieve contests", "Contest not found", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"items": contests,
	})
}

// GetContestDetail returns contest metadata, problems, rule-consistent standings, and submissions.
func (h *ContestHandler) GetContestDetail(w http.ResponseWriter, r *http.Request) {
	idOrCode := strings.TrimSpace(r.PathValue("id"))
	if idOrCode == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Contest identifier is required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "retrieve contest", "Contest not found", repository.ErrNilDB)
		return
	}
	viewer := firstNonEmptyQuery(r.URL.Query(), "user", "username")

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	detail, err := h.store.GetContestDetail(ctx, idOrCode, viewer)
	if err != nil {
		handleRepoError(w, "retrieve contest", "Contest not found", err)
		return
	}

	if h.standings != nil {
		if startT, perr := time.Parse(time.RFC3339, detail.Contest.StartTime); perr != nil || !time.Now().UTC().Before(startT.UTC()) {
			if live, lerr := h.standings.GetStandings(ctx, idOrCode); lerr == nil && live != nil {
				detail.Standings = live.Standings
			}
		}
	}

	response.JSON(w, http.StatusOK, detail)
}

// GetStandings returns current contest standings ranked by the contest's configured scoring rules.
func (h *ContestHandler) GetStandings(w http.ResponseWriter, r *http.Request) {
	idOrCode := strings.TrimSpace(r.PathValue("id"))
	if idOrCode == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Contest identifier is required")
		return
	}
	if h.standings == nil {
		handleRepoError(w, "retrieve standings", "Contest not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	standings, err := h.standings.GetStandings(ctx, idOrCode)
	if err != nil {
		if errors.Is(err, repository.ErrContestNotStarted) {
			response.Error(w, http.StatusForbidden, "contest_not_started", "Standings are not available before the contest starts")
			return
		}
		handleRepoError(w, "retrieve standings", "Contest not found", err)
		return
	}

	response.JSON(w, http.StatusOK, standings)
}

// GetParticipants returns the registered participants for a contest.
func (h *ContestHandler) GetParticipants(w http.ResponseWriter, r *http.Request) {
	idOrCode := strings.TrimSpace(r.PathValue("id"))
	if idOrCode == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Contest identifier is required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "retrieve participants", "Contest not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	participants, err := h.store.GetParticipants(ctx, idOrCode)
	if err != nil {
		handleRepoError(w, "retrieve participants", "Contest not found", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"items": participants,
	})
}

// RecalculateStandings recalculates participant scores & ranks, stores them, and broadcasts live updates.
func (h *ContestHandler) RecalculateStandings(w http.ResponseWriter, r *http.Request) {
	idOrCode := strings.TrimSpace(r.PathValue("id"))
	if idOrCode == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Contest identifier is required")
		return
	}
	if h.standings == nil {
		handleRepoError(w, "recalculate standings", "Contest not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	standings, err := h.standings.RecalculateAndBroadcast(ctx, idOrCode, nil)
	if err != nil {
		handleRepoError(w, "recalculate standings", "Contest not found", err)
		return
	}

	response.JSON(w, http.StatusOK, standings)
}

func handleContestRegistrationError(w http.ResponseWriter, action string, err error) {
	switch {
	case errors.Is(err, repository.ErrAlreadyRegistered):
		response.Error(w, http.StatusConflict, "already_registered", "User is already registered for this contest")
	case errors.Is(err, repository.ErrNotRegistered):
		response.Error(w, http.StatusNotFound, "not_registered", "User is not registered for this contest")
	case errors.Is(err, repository.ErrContestNotApproved):
		response.Error(w, http.StatusBadRequest, "contest_not_approved", "Cannot register for an unapproved contest")
	case errors.Is(err, repository.ErrContestCancelled):
		response.Error(w, http.StatusConflict, "contest_cancelled", "Cannot register for a cancelled contest")
	case errors.Is(err, repository.ErrContestEnded):
		response.Error(w, http.StatusConflict, "contest_ended", "Cannot register for a past contest")
	case errors.Is(err, repository.ErrContestAlreadyStarted):
		response.Error(w, http.StatusConflict, "contest_started", "Cannot unregister after the contest has started")
	default:
		handleRepoError(w, action, "Contest or user not found", err)
	}
}

// RegisterParticipant registers the authenticated user in a contest and broadcasts the updated standings.
func (h *ContestHandler) RegisterParticipant(w http.ResponseWriter, r *http.Request) {
	idOrCode := strings.TrimSpace(r.PathValue("id"))
	if idOrCode == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Contest identifier is required")
		return
	}
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "register participant", "Contest or user not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := h.store.RegisterParticipant(ctx, idOrCode, user.Username); err != nil {
		handleContestRegistrationError(w, "register participant", err)
		return
	}

	if h.standings != nil {
		_, _ = h.standings.RecalculateAndBroadcast(ctx, idOrCode, nil)
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"success":  true,
		"contest":  idOrCode,
		"username": user.Username,
	})
}

// UnregisterParticipant removes the authenticated user from an upcoming contest before it starts.
func (h *ContestHandler) UnregisterParticipant(w http.ResponseWriter, r *http.Request) {
	idOrCode := strings.TrimSpace(r.PathValue("id"))
	if idOrCode == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Contest identifier is required")
		return
	}
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "unregister participant", "Contest or user not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := h.store.UnregisterParticipant(ctx, idOrCode, user.Username); err != nil {
		handleContestRegistrationError(w, "unregister participant", err)
		return
	}

	if h.standings != nil {
		_, _ = h.standings.RecalculateAndBroadcast(ctx, idOrCode, nil)
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"success":  true,
		"contest":  idOrCode,
		"username": user.Username,
	})
}

// IssueWSTicket issues a short-lived, single-use ticket for authenticated browser WebSocket connections.
func (h *ContestHandler) IssueWSTicket(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	if h.tickets == nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", "WebSocket ticket service is not configured")
		return
	}

	ticket, err := h.tickets.IssueTicket(user.UserID)
	if err != nil {
		response.FromError(w, "issue websocket ticket", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"ticket":     ticket,
		"expires_in": h.tickets.TTLSeconds(),
	})
}

func (h *ContestHandler) authenticateWSRequest(ctx context.Context, r *http.Request) (*model.AuthUser, int, string, string) {
	if h.users == nil {
		return nil, http.StatusInternalServerError, "internal_error", "Authentication service is not configured"
	}

	var userID int64
	if ticket := strings.TrimSpace(r.URL.Query().Get("ticket")); ticket != "" {
		if h.tickets == nil {
			return nil, http.StatusUnauthorized, "unauthorized", "Invalid or expired WebSocket ticket"
		}
		uid, err := h.tickets.ConsumeTicket(ticket)
		if err != nil {
			return nil, http.StatusUnauthorized, "unauthorized", "Invalid or expired WebSocket ticket"
		}
		userID = uid
	} else {
		authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
		if authHeader == "" {
			return nil, http.StatusUnauthorized, "unauthorized", "WebSocket ticket or Authorization header is required"
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			return nil, http.StatusUnauthorized, "unauthorized", "Invalid authorization header format"
		}
		if h.tokens == nil {
			return nil, http.StatusInternalServerError, "internal_error", "Authentication service is not configured"
		}
		uid, err := h.tokens.VerifyToken(parts[1])
		if err != nil {
			return nil, http.StatusUnauthorized, "unauthorized", "Invalid or expired token"
		}
		userID = uid
	}

	user, err := h.users.GetAuthUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNilDB) {
			return nil, http.StatusServiceUnavailable, "database_unavailable", "SQL Server connection is unavailable"
		}
		return nil, http.StatusUnauthorized, "unauthorized", "User account not found"
	}
	if !user.IsActive {
		return nil, http.StatusUnauthorized, "unauthorized", "User account is disabled"
	}

	return user, http.StatusOK, "", ""
}

// ServeStandingsWS upgrades an authenticated & authorized HTTP connection to a contest WebSocket room.
func (h *ContestHandler) ServeStandingsWS(w http.ResponseWriter, r *http.Request) {
	idOrCode := strings.TrimSpace(r.PathValue("id"))
	if idOrCode == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Contest identifier is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	user, status, errCode, errMsg := h.authenticateWSRequest(ctx, r)
	if user == nil {
		response.Error(w, status, errCode, errMsg)
		return
	}

	if h.store == nil || h.standings == nil || h.hub == nil {
		handleRepoError(w, "connect contest websocket", "Contest not found", repository.ErrNilDB)
		return
	}

	access, err := h.store.GetContestAccessInfo(ctx, idOrCode, user.UserID)
	if err != nil {
		handleRepoError(w, "connect contest websocket", "Contest not found", err)
		return
	}
	if !strings.EqualFold(strings.TrimSpace(access.ReviewStatus), "approved") {
		response.Error(w, http.StatusForbidden, "contest_not_approved", "Contest is not approved")
		return
	}
	if strings.EqualFold(strings.TrimSpace(access.Status), "cancelled") {
		response.Error(w, http.StatusForbidden, "contest_cancelled", "Contest has been cancelled")
		return
	}
	if !model.IsAdmin(user.Role) && !access.IsParticipant {
		response.Error(w, http.StatusForbidden, "forbidden", "Only registered participants or admins can access this contest room")
		return
	}

	roomKey, initialStandings, err := h.standings.ResolveRoom(ctx, idOrCode)
	if err != nil {
		if errors.Is(err, repository.ErrContestNotStarted) {
			response.Error(w, http.StatusForbidden, "contest_not_started", "Standings are not available before the contest starts")
			return
		}
		handleRepoError(w, "connect contest websocket", "Contest not found", err)
		return
	}

	snapshotMsg := model.StandingsBroadcastMessage{
		Type:        "standings_snapshot",
		ContestID:   initialStandings.ContestID,
		ContestCode: initialStandings.ContestCode,
		ScoringType: initialStandings.ScoringType,
		Sequence:    initialStandings.Sequence,
		UpdatedAt:   initialStandings.UpdatedAt,
		Standings:   initialStandings.Standings,
	}
	initialBytes, err := json.Marshal(snapshotMsg)
	if err != nil {
		response.FromError(w, "marshal standings snapshot", err)
		return
	}

	conn, err := ws.Upgrade(w, r, h.allowedOrigin)
	if err != nil {
		switch {
		case errors.Is(err, ws.ErrOriginBlocked):
			response.Error(w, http.StatusForbidden, "origin_forbidden", "WebSocket origin not allowed")
		case errors.Is(err, ws.ErrNotWebSocket):
			response.Error(w, http.StatusBadRequest, "invalid_websocket_upgrade", err.Error())
		default:
			response.FromError(w, "upgrade websocket", err)
		}
		return
	}

	client := ws.NewClientWithUser(h.hub, roomKey, conn, user.UserID)
	client.Serve(initialBytes)
}

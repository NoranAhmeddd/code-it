package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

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
	RegisterParticipant(ctx context.Context, idOrCode, username string) error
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
		if live, lerr := h.standings.GetStandings(ctx, idOrCode); lerr == nil && live != nil {
			detail.Standings = live.Standings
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
		handleRepoError(w, "retrieve standings", "Contest not found", err)
		return
	}

	response.JSON(w, http.StatusOK, standings)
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

// RegisterParticipant registers a user in a contest and broadcasts the updated participant roster.
func (h *ContestHandler) RegisterParticipant(w http.ResponseWriter, r *http.Request) {
	idOrCode := strings.TrimSpace(r.PathValue("id"))
	if idOrCode == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Contest identifier is required")
		return
	}
	if h.store == nil {
		handleRepoError(w, "register participant", "Contest or user not found", repository.ErrNilDB)
		return
	}

	var req model.RegisterContestRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "Invalid request body")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "username is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := h.store.RegisterParticipant(ctx, idOrCode, req.Username); err != nil {
		handleRepoError(w, "register participant", "Contest or user not found", err)
		return
	}

	if h.standings != nil {
		_, _ = h.standings.RecalculateAndBroadcast(ctx, idOrCode, nil)
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"success":  true,
		"contest":  idOrCode,
		"username": req.Username,
	})
}

// ServeStandingsWS upgrades an HTTP connection to a contest WebSocket room and streams live standings.
func (h *ContestHandler) ServeStandingsWS(w http.ResponseWriter, r *http.Request) {
	idOrCode := strings.TrimSpace(r.PathValue("id"))
	if idOrCode == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Contest identifier is required")
		return
	}
	if h.standings == nil || h.hub == nil {
		handleRepoError(w, "connect contest websocket", "Contest not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	roomKey, initialStandings, err := h.standings.ResolveRoom(ctx, idOrCode)
	if err != nil {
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

	client := ws.NewClient(h.hub, roomKey, conn)
	client.Serve(initialBytes)
}

package router

import (
	"database/sql"
	"net/http"
	"os"

	"github.com/NoranAhmeddd/code-it/backend/internal/config"
	"github.com/NoranAhmeddd/code-it/backend/internal/handler"
	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
	"github.com/NoranAhmeddd/code-it/backend/internal/service"
	"github.com/NoranAhmeddd/code-it/backend/internal/ws"
)

// New constructs the main HTTP router and middleware pipeline for the API.
func New(cfg *config.Config, db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	corsOrigin := "*"
	if cfg != nil && cfg.Server.CORSOrigin != "" {
		corsOrigin = cfg.Server.CORSOrigin
	}

	healthHandler := handler.NewHealthHandler(db)
	problemRepo := repository.NewProblemRepository(db)
	problemHandler := handler.NewProblemHandler(problemRepo)
	userRepo := repository.NewUserRepository(db)
	leaderboardHandler := handler.NewLeaderboardHandler(userRepo)

	contestRepo := repository.NewContestRepository(db)
	submissionRepo := repository.NewSubmissionRepository(db)
	standingsHub := ws.NewStandingsHub()
	standingsService := service.NewContestStandingsService(contestRepo, submissionRepo, standingsHub)
	contestHandler := handler.NewContestHandler(contestRepo, standingsService, standingsHub, corsOrigin)
	submissionHandler := handler.NewSubmissionHandlerWithCallbackToken(
		submissionRepo,
		standingsService,
		os.Getenv("JUDGE_CALLBACK_TOKEN"),
	)

	// Health & readiness checks
	mux.HandleFunc("GET /api/health", healthHandler.Liveness)
	mux.HandleFunc("GET /api/health/db", healthHandler.Readiness)
	mux.HandleFunc("GET /api/ready", healthHandler.Readiness)

	// Problemset & tags APIs (Issue #39)
	mux.HandleFunc("GET /api/problems", problemHandler.GetAllProblems)
	mux.HandleFunc("GET /api/problems/{id}", problemHandler.GetProblem)
	mux.HandleFunc("GET /api/tags", problemHandler.GetTags)

	// Global leaderboards, ratings & rankings APIs (Issues #38 & #40)
	mux.HandleFunc("GET /api/leaderboard", leaderboardHandler.GetLeaderboard)
	mux.HandleFunc("GET /api/rankings", leaderboardHandler.GetLeaderboard)
	mux.HandleFunc("GET /api/rankings/{username}", leaderboardHandler.GetUserRatingHistory)
	mux.HandleFunc("GET /api/users/{username}/rating-history", leaderboardHandler.GetUserRatingHistory)

	// Contest scoring, standings & live WebSocket room APIs
	mux.HandleFunc("GET /api/contests", contestHandler.GetContests)
	mux.HandleFunc("GET /api/contests/{id}", contestHandler.GetContestDetail)
	mux.HandleFunc("GET /api/contests/{id}/standings", contestHandler.GetStandings)
	mux.HandleFunc("POST /api/contests/{id}/register", contestHandler.RegisterParticipant)
	mux.HandleFunc("POST /api/contests/{id}/recalculate", contestHandler.RecalculateStandings)
	mux.HandleFunc("GET /api/ws/contests/{id}", contestHandler.ServeStandingsWS)
	mux.HandleFunc("GET /ws/contests/{id}", contestHandler.ServeStandingsWS)

	// Submissions & judge result APIs
	mux.HandleFunc("GET /api/submissions", submissionHandler.GetSubmissions)
	mux.HandleFunc("POST /api/submissions", submissionHandler.CreateSubmission)
	mux.HandleFunc("PATCH /api/submissions/{id}/judge", submissionHandler.JudgeSubmission)
	mux.HandleFunc("POST /api/submissions/{id}/judge", submissionHandler.JudgeSubmission)

	// Planned backend modules plug in here (e.g., auth, blogs).

	// Consistent JSON 404 fallback
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusNotFound, "not_found", "Endpoint not found")
	})

	return middleware.Chain(
		mux,
		middleware.Recover,
		middleware.RequestLogger,
		middleware.CORS(corsOrigin),
	)
}

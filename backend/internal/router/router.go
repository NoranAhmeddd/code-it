package router

import (
	"database/sql"
	"net/http"

	"github.com/NoranAhmeddd/code-it/backend/internal/config"
	"github.com/NoranAhmeddd/code-it/backend/internal/handler"
	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

// New constructs the main HTTP router and middleware pipeline for the API.
func New(cfg *config.Config, db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	healthHandler := handler.NewHealthHandler(db)
	problemRepo := repository.NewProblemRepository(db)
	problemHandler := handler.NewProblemHandler(problemRepo)

	// Health & readiness checks
	mux.HandleFunc("GET /api/health", healthHandler.Liveness)
	mux.HandleFunc("GET /api/health/db", healthHandler.Readiness)
	mux.HandleFunc("GET /api/ready", healthHandler.Readiness)

	// Core problem endpoint (demonstrating active DB -> repository -> handler flow)
	mux.HandleFunc("GET /api/problems", problemHandler.GetAllProblems)

	// Planned backend modules plug in here (e.g., auth, users, contests, submissions, blogs).

	// Consistent JSON 404 fallback
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusNotFound, "not_found", "Endpoint not found")
	})

	corsOrigin := "*"
	if cfg != nil && cfg.Server.CORSOrigin != "" {
		corsOrigin = cfg.Server.CORSOrigin
	}

	return middleware.Chain(
		mux,
		middleware.Recover,
		middleware.RequestLogger,
		middleware.CORS(corsOrigin),
	)
}

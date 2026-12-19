package router

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/auth"
	"github.com/NoranAhmeddd/code-it/backend/internal/config"
	"github.com/NoranAhmeddd/code-it/backend/internal/email"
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

	var jwtSecret string
	var tokenTTL time.Duration
	var smtpHost, smtpPort, smtpEmail, smtpPassword, appBaseURL string
	var verificationTTL time.Duration
	if cfg != nil {
		jwtSecret = cfg.Auth.JWTSecret
		tokenTTL = cfg.Auth.TokenTTL
		smtpHost = cfg.Email.SMTPHost
		smtpPort = cfg.Email.SMTPPort
		smtpEmail = cfg.Email.SMTPEmail
		smtpPassword = cfg.Email.SMTPPassword
		appBaseURL = cfg.Email.AppBaseURL
		verificationTTL = cfg.Email.VerificationTokenTTL
	}
	tokenManager := auth.NewTokenManager(jwtSecret, tokenTTL)
	emailSender := email.NewSMTPSender(smtpHost, smtpPort, smtpEmail, smtpPassword)
	authService := service.NewAuthService(userRepo, tokenManager, emailSender, appBaseURL, verificationTTL)
	authHandler := handler.NewAuthHandler(authService)
	requireAuth := middleware.Authenticate(tokenManager, userRepo)

	contestRepo := repository.NewContestRepository(db)
	submissionRepo := repository.NewSubmissionRepository(db)
	blogRepo := repository.NewBlogRepository(db)
	standingsHub := ws.NewStandingsHub()
	standingsService := service.NewContestStandingsService(contestRepo, submissionRepo, standingsHub)
	wsTicketManager := auth.NewWSTicketManager(60 * time.Second)
	contestHandler := handler.NewContestHandler(contestRepo, standingsService, standingsHub, corsOrigin).
		WithWSAuth(tokenManager, wsTicketManager, userRepo)
	submissionHandler := handler.NewSubmissionHandler(submissionRepo, standingsService)
	blogHandler := handler.NewBlogHandler(blogRepo)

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
	requireAdmin := middleware.RequireAdmin()
	mux.HandleFunc("GET /api/contests", contestHandler.GetContests)
	mux.HandleFunc("GET /api/contests/{id}", contestHandler.GetContestDetail)
	mux.HandleFunc("GET /api/contests/{id}/standings", contestHandler.GetStandings)
	mux.HandleFunc("GET /api/contests/{id}/participants", contestHandler.GetParticipants)
	mux.Handle("POST /api/contests/{id}/register", requireAuth(http.HandlerFunc(contestHandler.RegisterParticipant)))
	mux.Handle("DELETE /api/contests/{id}/register", requireAuth(http.HandlerFunc(contestHandler.UnregisterParticipant)))
	mux.Handle("POST /api/contests/{id}/recalculate", middleware.Chain(http.HandlerFunc(contestHandler.RecalculateStandings), requireAuth, requireAdmin))
	mux.Handle("POST /api/ws/ticket", requireAuth(http.HandlerFunc(contestHandler.IssueWSTicket)))
	mux.HandleFunc("GET /api/ws/contests/{id}", contestHandler.ServeStandingsWS)
	mux.HandleFunc("GET /ws/contests/{id}", contestHandler.ServeStandingsWS)

	// Submissions & judge result APIs
	mux.HandleFunc("GET /api/submissions", submissionHandler.GetSubmissions)
	mux.HandleFunc("POST /api/submissions", submissionHandler.CreateSubmission)
	mux.HandleFunc("PATCH /api/submissions/{id}/judge", submissionHandler.JudgeSubmission)
	mux.HandleFunc("POST /api/submissions/{id}/judge", submissionHandler.JudgeSubmission)

	// Authentication & role-based access APIs
	mux.HandleFunc("POST /api/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/auth/verify-email", authHandler.VerifyEmail)
	mux.HandleFunc("GET /api/auth/verify-email", authHandler.VerifyEmail)
	mux.HandleFunc("POST /api/auth/resend-verification", authHandler.ResendVerification)
	mux.Handle("GET /api/auth/me", requireAuth(http.HandlerFunc(authHandler.Me)))

	// Blogs, comments & problem editorials APIs
	mux.HandleFunc("GET /api/blogs", blogHandler.ListBlogs)
	mux.HandleFunc("GET /api/blogs/{id}", blogHandler.GetBlog)
	mux.Handle("POST /api/blogs", requireAuth(http.HandlerFunc(blogHandler.CreateBlog)))
	mux.Handle("PUT /api/blogs/{id}", requireAuth(http.HandlerFunc(blogHandler.UpdateBlog)))
	mux.Handle("PATCH /api/blogs/{id}/status", middleware.Chain(http.HandlerFunc(blogHandler.UpdateBlogStatus), requireAuth, requireAdmin))
	mux.Handle("DELETE /api/blogs/{id}", requireAuth(http.HandlerFunc(blogHandler.DeleteBlog)))

	mux.HandleFunc("GET /api/blogs/{id}/comments", blogHandler.ListComments)
	mux.Handle("POST /api/blogs/{id}/comments", requireAuth(http.HandlerFunc(blogHandler.CreateComment)))
	mux.Handle("DELETE /api/blogs/{id}/comments/{commentId}", requireAuth(http.HandlerFunc(blogHandler.DeleteComment)))

	mux.HandleFunc("GET /api/problems/{id}/editorial", blogHandler.GetProblemEditorial)
	mux.Handle("POST /api/problems/{id}/editorial", middleware.Chain(http.HandlerFunc(blogHandler.UpsertProblemEditorial), requireAuth, requireAdmin))
	mux.Handle("PUT /api/problems/{id}/editorial", middleware.Chain(http.HandlerFunc(blogHandler.UpsertProblemEditorial), requireAuth, requireAdmin))
	mux.Handle("DELETE /api/problems/{id}/editorial", middleware.Chain(http.HandlerFunc(blogHandler.DeleteProblemEditorial), requireAuth, requireAdmin))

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

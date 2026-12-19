package router

import (
	"database/sql"
    "net/http"
    "os"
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
	"github.com/gin-gonic/gin"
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
	profileHandler := handler.NewProfileHandler(userRepo)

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
	optionalAuth := middleware.OptionalAuthenticate(tokenManager, userRepo)

	contestRepo := repository.NewContestRepository(db)
	submissionRepo := repository.NewSubmissionRepository(db)
	blogRepo := repository.NewBlogRepository(db)
	standingsHub := ws.NewStandingsHub()
	standingsService := service.NewContestStandingsService(contestRepo, submissionRepo, standingsHub)
	wsTicketManager := auth.NewWSTicketManager(60 * time.Second)
contestHandler := handler.NewContestHandler(contestRepo, standingsService, standingsHub, corsOrigin).
    WithWSAuth(tokenManager, wsTicketManager, userRepo)

ratingService := service.NewContestRatingService(contestRepo, standingsService)
statsService := service.NewStatsService(userRepo)
friendshipRepo := repository.NewFriendshipRepository(db)
friendshipService := service.NewFriendshipService(friendshipRepo)

ratingHandler := handler.NewRatingHandler(ratingService)
statsHandler := handler.NewStatsHandler(statsService)
friendshipHandler := handler.NewFriendshipHandler(friendshipService)

submissionHandler := handler.NewSubmissionHandlerWithCallbackToken(
    submissionRepo,
    standingsService,
    os.Getenv("JUDGE_CALLBACK_TOKEN"),
)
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
	mux.Handle("GET /api/blogs", optionalAuth(http.HandlerFunc(blogHandler.ListBlogs)))
	mux.Handle("GET /api/blogs/{id}", optionalAuth(http.HandlerFunc(blogHandler.GetBlog)))
	mux.Handle("POST /api/blogs", requireAuth(http.HandlerFunc(blogHandler.CreateBlog)))
	mux.Handle("PUT /api/blogs/{id}", requireAuth(http.HandlerFunc(blogHandler.UpdateBlog)))
	mux.Handle("PATCH /api/blogs/{id}/status", middleware.Chain(http.HandlerFunc(blogHandler.UpdateBlogStatus), requireAuth, requireAdmin))
	mux.Handle("DELETE /api/blogs/{id}", requireAuth(http.HandlerFunc(blogHandler.DeleteBlog)))
	mux.Handle("POST /api/blogs/{id}/like", requireAuth(http.HandlerFunc(blogHandler.ToggleBlogLike)))

	mux.Handle("GET /api/blogs/{id}/comments", optionalAuth(http.HandlerFunc(blogHandler.ListComments)))
	mux.Handle("POST /api/blogs/{id}/comments", requireAuth(http.HandlerFunc(blogHandler.CreateComment)))
	mux.Handle("DELETE /api/blogs/{id}/comments/{commentId}", requireAuth(http.HandlerFunc(blogHandler.DeleteComment)))
	mux.Handle("POST /api/blogs/{id}/comments/{commentId}/like", requireAuth(http.HandlerFunc(blogHandler.ToggleCommentLike)))

	mux.HandleFunc("GET /api/problems/{id}/editorial", blogHandler.GetProblemEditorial)
	mux.Handle("POST /api/problems/{id}/editorial", middleware.Chain(http.HandlerFunc(blogHandler.UpsertProblemEditorial), requireAuth, requireAdmin))
	mux.Handle("PUT /api/problems/{id}/editorial", middleware.Chain(http.HandlerFunc(blogHandler.UpsertProblemEditorial), requireAuth, requireAdmin))
	mux.Handle("DELETE /api/problems/{id}/editorial", middleware.Chain(http.HandlerFunc(blogHandler.DeleteProblemEditorial), requireAuth, requireAdmin))

	// User profile management APIs (Gin framework)
	gin.SetMode(gin.ReleaseMode)
	ginEngine := gin.New()
	ginEngine.Use(gin.Recovery())

	authMiddleware := middleware.RequireGinAuthWithJWT(tokenManager, userRepo)
	ownerOrAdmin := middleware.RequireProfileOwnerOrAdmin("username")

	ginEngine.GET("/api/users/:username", profileHandler.GetProfile)
	ginEngine.GET("/api/users/:username/profile", profileHandler.GetProfile)
	ginEngine.PUT("/api/users/:username", authMiddleware, ownerOrAdmin, profileHandler.UpdateProfile)
	ginEngine.PATCH("/api/users/:username", authMiddleware, ownerOrAdmin, profileHandler.UpdateProfile)
	ginEngine.PUT("/api/users/:username/profile", authMiddleware, ownerOrAdmin, profileHandler.UpdateProfile)
	ginEngine.PATCH("/api/users/:username/profile", authMiddleware, ownerOrAdmin, profileHandler.UpdateProfile)
	ginEngine.GET("/api/profile", authMiddleware, profileHandler.GetMyProfile)
	ginEngine.PUT("/api/profile", authMiddleware, profileHandler.UpdateMyProfile)
	ginEngine.PATCH("/api/profile", authMiddleware, profileHandler.UpdateMyProfile)

	// Contest Elo rating APIs (Gin framework)
	ginEngine.GET("/api/contests/:id/ratings", ratingHandler.GetContestRatings)
	ginEngine.POST("/api/contests/:id/ratings", authMiddleware, ratingHandler.FinalizeContestRatings)
	ginEngine.POST("/api/contests/:id/finalize-ratings", authMiddleware, ratingHandler.FinalizeContestRatings)

	// User statistics & activity tracking APIs (Gin framework)
	ginEngine.GET("/api/users/:username/stats", statsHandler.GetUserStats)
	ginEngine.GET("/api/users/:username/statistics", statsHandler.GetUserStats)
	ginEngine.GET("/api/users/:username/activity", statsHandler.GetUserActivity)
	ginEngine.GET("/api/dashboard/stats", authMiddleware, statsHandler.GetDashboardStats)
	ginEngine.GET("/api/profile/stats", authMiddleware, statsHandler.GetDashboardStats)

	// User relationship / friendship APIs (Gin framework)
	ginEngine.GET("/api/friends", authMiddleware, friendshipHandler.GetMyFriends)
	ginEngine.GET("/api/users/:username/friends", friendshipHandler.GetUserFriends)
	ginEngine.GET("/api/friends/requests", authMiddleware, friendshipHandler.GetMyFriendRequests)
	ginEngine.GET("/api/users/:username/friend-requests", authMiddleware, ownerOrAdmin, friendshipHandler.GetUserFriendRequests)
	ginEngine.POST("/api/friends/requests", authMiddleware, friendshipHandler.SendFriendRequest)
	ginEngine.POST("/api/friends/requests/:username/accept", authMiddleware, friendshipHandler.AcceptFriendRequest)
	ginEngine.POST("/api/friends/requests/:username/reject", authMiddleware, friendshipHandler.RejectFriendRequest)
	ginEngine.DELETE("/api/friends/requests/:username", authMiddleware, friendshipHandler.CancelFriendRequest)
	ginEngine.DELETE("/api/friends/:username", authMiddleware, friendshipHandler.RemoveFriend)

	mux.Handle("GET /api/users/{username}", ginEngine)
	mux.Handle("GET /api/users/{username}/profile", ginEngine)
	mux.Handle("PUT /api/users/{username}", ginEngine)
	mux.Handle("PATCH /api/users/{username}", ginEngine)
	mux.Handle("PUT /api/users/{username}/profile", ginEngine)
	mux.Handle("PATCH /api/users/{username}/profile", ginEngine)
	mux.Handle("GET /api/profile", ginEngine)
	mux.Handle("PUT /api/profile", ginEngine)
	mux.Handle("PATCH /api/profile", ginEngine)
	mux.Handle("GET /api/contests/{id}/ratings", ginEngine)
	mux.Handle("POST /api/contests/{id}/ratings", ginEngine)
	mux.Handle("POST /api/contests/{id}/finalize-ratings", ginEngine)
	mux.Handle("GET /api/users/{username}/stats", ginEngine)
	mux.Handle("GET /api/users/{username}/statistics", ginEngine)
	mux.Handle("GET /api/users/{username}/activity", ginEngine)
	mux.Handle("GET /api/dashboard/stats", ginEngine)
	mux.Handle("GET /api/profile/stats", ginEngine)
	mux.Handle("GET /api/friends", ginEngine)
	mux.Handle("GET /api/users/{username}/friends", ginEngine)
	mux.Handle("GET /api/friends/requests", ginEngine)
	mux.Handle("GET /api/users/{username}/friend-requests", ginEngine)
	mux.Handle("POST /api/friends/requests", ginEngine)
	mux.Handle("POST /api/friends/requests/{username}/accept", ginEngine)
	mux.Handle("POST /api/friends/requests/{username}/reject", ginEngine)
	mux.Handle("DELETE /api/friends/requests/{username}", ginEngine)
	mux.Handle("DELETE /api/friends/{username}", ginEngine)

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

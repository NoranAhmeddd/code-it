package service

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/auth"
	"github.com/NoranAhmeddd/code-it/backend/internal/email"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
	"golang.org/x/crypto/bcrypt"
)

// UserAuthStore defines the repository operations needed for authentication and email verification.
type UserAuthStore interface {
	CreateUser(ctx context.Context, username, email, passwordHash string, displayName *string) (*model.UserAuth, error)
	GetUserByEmail(ctx context.Context, email string) (*model.UserAuth, error)
	UpdateLastLogin(ctx context.Context, userID int64) error
	CreateEmailVerificationToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) (*model.EmailVerificationToken, error)
	ConsumeEmailVerificationToken(ctx context.Context, tokenHash string) (int64, error)
	InvalidateUserEmailVerificationTokens(ctx context.Context, userID int64) error
}

// TokenGenerator creates signed JWT access tokens for authenticated users.
type TokenGenerator interface {
	GenerateToken(userID int64, username, role string) (string, error)
}

// EmailSender sends transactional verification emails.
type EmailSender interface {
	SendVerificationEmail(ctx context.Context, toEmail, username, verifyURL string) error
}

type AuthService struct {
	users           UserAuthStore
	tokens          TokenGenerator
	emailSender     EmailSender
	appBaseURL      string
	verificationTTL time.Duration
}

func NewAuthService(
	users UserAuthStore,
	tokens TokenGenerator,
	emailSender EmailSender,
	appBaseURL string,
	verificationTTL time.Duration,
) *AuthService {
	cleanBaseURL := strings.TrimRight(strings.TrimSpace(appBaseURL), "/")
	if cleanBaseURL == "" {
		cleanBaseURL = "http://localhost:8080"
	}
	if verificationTTL <= 0 {
		verificationTTL = 24 * time.Hour
	}
	return &AuthService{
		users:           users,
		tokens:          tokens,
		emailSender:     emailSender,
		appBaseURL:      cleanBaseURL,
		verificationTTL: verificationTTL,
	}
}

func toSafeAuthUser(u *model.UserAuth) model.AuthUser {
	return model.AuthUser{
		UserID:          u.UserID,
		Username:        u.Username,
		Email:           u.Email,
		DisplayName:     u.DisplayName,
		Role:            u.Role,
		IsActive:        u.IsActive,
		IsEmailVerified: u.IsEmailVerified,
		Rating:          u.Rating,
		MaxRating:       u.MaxRating,
	}
}

func (s *AuthService) issueAndSendVerificationEmail(ctx context.Context, user *model.UserAuth) error {
	if s.emailSender == nil {
		return response.NewAppError(http.StatusServiceUnavailable, "email_service_unavailable", "Email verification service is not configured", email.ErrEmailNotConfigured)
	}

	rawToken, tokenHash, err := auth.GenerateVerificationToken()
	if err != nil {
		return err
	}

	expiresAt := time.Now().UTC().Add(s.verificationTTL)
	if _, err := s.users.CreateEmailVerificationToken(ctx, user.UserID, tokenHash, expiresAt); err != nil {
		if errors.Is(err, repository.ErrNilDB) {
			return response.NewAppError(http.StatusServiceUnavailable, "database_unavailable", "SQL Server connection is unavailable", err)
		}
		return err
	}

	verifyURL := s.appBaseURL + "/api/auth/verify-email?token=" + url.QueryEscape(rawToken)
	if err := s.emailSender.SendVerificationEmail(ctx, user.Email, user.Username, verifyURL); err != nil {
		if errors.Is(err, email.ErrEmailNotConfigured) {
			return response.NewAppError(http.StatusServiceUnavailable, "email_service_unavailable", "Email verification service is not configured", err)
		}
		return response.NewAppError(http.StatusBadGateway, "email_delivery_failed", "Failed to send verification email", err)
	}

	return nil
}

// Register validates input, creates an unverified user with the 'User' role, and sends a verification email.
func (s *AuthService) Register(ctx context.Context, req model.RegisterRequest) (*model.AuthUser, error) {
	if s == nil || s.users == nil {
		return nil, response.NewAppError(http.StatusServiceUnavailable, "database_unavailable", "SQL Server connection is unavailable", repository.ErrNilDB)
	}

	username := strings.TrimSpace(req.Username)
	if username == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "username is required", nil)
	}
	if len(username) < 3 || len(username) > 50 {
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "username must be between 3 and 50 characters", nil)
	}

	emailAddr := strings.TrimSpace(req.Email)
	if emailAddr == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "email is required", nil)
	}
	parsedEmail, err := mail.ParseAddress(emailAddr)
	if err != nil || parsedEmail.Address != emailAddr {
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "valid email is required", nil)
	}

	if len(req.Password) < 8 {
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "password must be at least 8 characters", nil)
	}
	if len(req.Password) > 72 {
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "password must not exceed 72 characters", nil)
	}

	var displayName *string
	if req.DisplayName != nil {
		trimmed := strings.TrimSpace(*req.DisplayName)
		if len(trimmed) > 100 {
			return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "display_name must not exceed 100 characters", nil)
		}
		if trimmed != "" {
			displayName = &trimmed
		}
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	created, err := s.users.CreateUser(ctx, username, emailAddr, string(hashBytes), displayName)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNilDB):
			return nil, response.NewAppError(http.StatusServiceUnavailable, "database_unavailable", "SQL Server connection is unavailable", err)
		case errors.Is(err, repository.ErrDuplicateUsername):
			return nil, response.NewAppError(http.StatusConflict, "conflict", "Username already exists", err)
		case errors.Is(err, repository.ErrDuplicateEmail):
			return nil, response.NewAppError(http.StatusConflict, "conflict", "Email already exists", err)
		default:
			return nil, err
		}
	}

	if err := s.issueAndSendVerificationEmail(ctx, created); err != nil {
		return nil, err
	}

	safe := toSafeAuthUser(created)
	return &safe, nil
}

// Login authenticates a verified, active user by email and password and returns a signed JWT access token.
func (s *AuthService) Login(ctx context.Context, req model.LoginRequest) (*model.AuthResponse, error) {
	if s == nil || s.users == nil {
		return nil, response.NewAppError(http.StatusServiceUnavailable, "database_unavailable", "SQL Server connection is unavailable", repository.ErrNilDB)
	}

	emailAddr := strings.TrimSpace(req.Email)
	if emailAddr == "" || req.Password == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "validation_error", "email and password are required", nil)
	}

	user, err := s.users.GetUserByEmail(ctx, emailAddr)
	if err != nil {
		if errors.Is(err, repository.ErrNilDB) {
			return nil, response.NewAppError(http.StatusServiceUnavailable, "database_unavailable", "SQL Server connection is unavailable", err)
		}
		if errors.Is(err, repository.ErrNotFound) {
			return nil, response.NewAppError(http.StatusUnauthorized, "invalid_credentials", "Invalid email or password", nil)
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, response.NewAppError(http.StatusUnauthorized, "invalid_credentials", "Invalid email or password", nil)
	}

	if !user.IsActive {
		return nil, response.NewAppError(http.StatusForbidden, "account_disabled", "User account is disabled", nil)
	}

	if !user.IsEmailVerified {
		return nil, response.NewAppError(http.StatusForbidden, "email_not_verified", "Please verify your email address before logging in", nil)
	}

	if s.tokens == nil {
		return nil, response.NewAppError(http.StatusInternalServerError, "internal_error", "Authentication token service is not configured", nil)
	}

	token, err := s.tokens.GenerateToken(user.UserID, user.Username, user.Role)
	if err != nil {
		return nil, err
	}

	if err := s.users.UpdateLastLogin(ctx, user.UserID); err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		Token: token,
		User:  toSafeAuthUser(user),
	}, nil
}

// VerifyEmail consumes a single-use verification token and marks the user's email as verified.
func (s *AuthService) VerifyEmail(ctx context.Context, rawToken string) error {
	if s == nil || s.users == nil {
		return response.NewAppError(http.StatusServiceUnavailable, "database_unavailable", "SQL Server connection is unavailable", repository.ErrNilDB)
	}

	cleanToken := strings.TrimSpace(rawToken)
	if cleanToken == "" {
		return response.NewAppError(http.StatusBadRequest, "validation_error", "verification token is required", nil)
	}

	tokenHash := auth.HashVerificationToken(cleanToken)
	_, err := s.users.ConsumeEmailVerificationToken(ctx, tokenHash)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNilDB):
			return response.NewAppError(http.StatusServiceUnavailable, "database_unavailable", "SQL Server connection is unavailable", err)
		case errors.Is(err, repository.ErrNotFound):
			return response.NewAppError(http.StatusBadRequest, "invalid_token", "Invalid verification token", err)
		case errors.Is(err, repository.ErrVerificationTokenUsed):
			return response.NewAppError(http.StatusBadRequest, "token_used", "Verification token has already been used", err)
		case errors.Is(err, repository.ErrVerificationTokenExpired):
			return response.NewAppError(http.StatusBadRequest, "token_expired", "Verification token has expired", err)
		default:
			return err
		}
	}

	return nil
}

// ResendVerification invalidates prior unused tokens and sends a fresh verification email if the account is unverified.
func (s *AuthService) ResendVerification(ctx context.Context, rawEmail string) (string, error) {
	if s == nil || s.users == nil {
		return "", response.NewAppError(http.StatusServiceUnavailable, "database_unavailable", "SQL Server connection is unavailable", repository.ErrNilDB)
	}

	emailAddr := strings.TrimSpace(rawEmail)
	if emailAddr == "" {
		return "", response.NewAppError(http.StatusBadRequest, "validation_error", "email is required", nil)
	}
	parsedEmail, err := mail.ParseAddress(emailAddr)
	if err != nil || parsedEmail.Address != emailAddr {
		return "", response.NewAppError(http.StatusBadRequest, "validation_error", "valid email is required", nil)
	}

	const genericMsg = "If an unverified account exists for that email, a verification link has been sent."

	user, err := s.users.GetUserByEmail(ctx, emailAddr)
	if err != nil {
		if errors.Is(err, repository.ErrNilDB) {
			return "", response.NewAppError(http.StatusServiceUnavailable, "database_unavailable", "SQL Server connection is unavailable", err)
		}
		if errors.Is(err, repository.ErrNotFound) {
			return genericMsg, nil
		}
		return "", err
	}

	if !user.IsActive {
		return genericMsg, nil
	}
	if user.IsEmailVerified {
		return "Email is already verified", nil
	}

	if err := s.users.InvalidateUserEmailVerificationTokens(ctx, user.UserID); err != nil {
		return "", err
	}

	if err := s.issueAndSendVerificationEmail(ctx, user); err != nil {
		return "", err
	}

	return genericMsg, nil
}

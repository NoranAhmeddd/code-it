package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/auth"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
	"github.com/NoranAhmeddd/code-it/backend/internal/service"
)

type stubAuthStore struct {
	registered       *model.UserAuth
	createErr        error
	userByEmail      *model.UserAuth
	loginCalls       int
	lastPassHash     string
	createdTokenHash string
	consumedHash     string
	consumeErr       error
	invalidatedFor   int64
}

func (s *stubAuthStore) CreateUser(_ context.Context, username, email, passwordHash string, displayName *string) (*model.UserAuth, error) {
	if s.createErr != nil {
		return nil, s.createErr
	}
	s.lastPassHash = passwordHash
	u := &model.UserAuth{
		UserID:          101,
		Username:        username,
		Email:           email,
		DisplayName:     displayName,
		PasswordHash:    passwordHash,
		Role:            model.RoleUser,
		IsActive:        true,
		IsEmailVerified: false,
		Rating:          1500,
		MaxRating:       1500,
	}
	s.registered = u
	return u, nil
}

func (s *stubAuthStore) GetUserByEmail(_ context.Context, email string) (*model.UserAuth, error) {
	if s.userByEmail == nil || !strings.EqualFold(s.userByEmail.Email, strings.TrimSpace(email)) {
		return nil, repository.ErrNotFound
	}
	return s.userByEmail, nil
}

func (s *stubAuthStore) UpdateLastLogin(_ context.Context, _ int64) error {
	s.loginCalls++
	return nil
}

func (s *stubAuthStore) CreateEmailVerificationToken(_ context.Context, userID int64, tokenHash string, expiresAt time.Time) (*model.EmailVerificationToken, error) {
	s.createdTokenHash = tokenHash
	return &model.EmailVerificationToken{
		TokenID:   1,
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}, nil
}

func (s *stubAuthStore) ConsumeEmailVerificationToken(_ context.Context, tokenHash string) (int64, error) {
	s.consumedHash = tokenHash
	if s.consumeErr != nil {
		return 0, s.consumeErr
	}
	return 101, nil
}

func (s *stubAuthStore) InvalidateUserEmailVerificationTokens(_ context.Context, userID int64) error {
	s.invalidatedFor = userID
	return nil
}

type stubEmailSender struct {
	sentTo    string
	verifyURL string
	sendCount int
}

func (s *stubEmailSender) SendVerificationEmail(_ context.Context, toEmail, _ string, verifyURL string) error {
	s.sentTo = toEmail
	s.verifyURL = verifyURL
	s.sendCount++
	return nil
}

func TestRegisterRejectsRoleAndRoleID(t *testing.T) {
	store := &stubAuthStore{}
	mailer := &stubEmailSender{}
	tokens := auth.NewTokenManager("test-secret", time.Hour)
	authSvc := service.NewAuthService(store, tokens, mailer, "http://localhost:5173", 24*time.Hour)
	h := NewAuthHandler(authSvc)

	for _, payload := range []string{
		`{"username":"newuser","email":"new@example.com","password":"password123","role":"Admin"}`,
		`{"username":"newuser","email":"new@example.com","password":"password123","role_id":1}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/register", strings.NewReader(payload))
		rec := httptest.NewRecorder()
		h.Register(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for payload %s, got %d (%s)", payload, rec.Code, rec.Body.String())
		}
		if store.registered != nil {
			t.Fatal("expected CreateUser not to be called when role/role_id is provided")
		}
	}
}

func TestRegisterCreatesUnverifiedUserAndSendsVerificationEmail(t *testing.T) {
	store := &stubAuthStore{}
	mailer := &stubEmailSender{}
	tokens := auth.NewTokenManager("test-secret", time.Hour)
	authSvc := service.NewAuthService(store, tokens, mailer, "http://localhost:5173", 24*time.Hour)
	h := NewAuthHandler(authSvc)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", strings.NewReader(`{
		"username":"newuser",
		"email":"new@example.com",
		"password":"password123",
		"display_name":"New User"
	}`))
	rec := httptest.NewRecorder()
	h.Register(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("got status %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "password_hash") || strings.Contains(rec.Body.String(), store.lastPassHash) {
		t.Fatal("response must never expose password hash")
	}

	var resp struct {
		User model.AuthUser `json:"user"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.User.Role != model.RoleUser {
		t.Fatalf("got role %q, want %q", resp.User.Role, model.RoleUser)
	}
	if resp.User.IsEmailVerified {
		t.Fatal("newly registered user must start unverified")
	}
	if mailer.sendCount != 1 || mailer.sentTo != "new@example.com" {
		t.Fatalf("expected verification email sent to new@example.com, got count=%d to=%q", mailer.sendCount, mailer.sentTo)
	}
	parsedURL, err := url.Parse(mailer.verifyURL)
	if err != nil {
		t.Fatalf("parse verifyURL: %v", err)
	}
	if parsedURL.Path != "/api/auth/verify-email" {
		t.Fatalf("got verifyURL path %q, want /api/auth/verify-email", parsedURL.Path)
	}
	rawToken := parsedURL.Query().Get("token")
	if rawToken == "" || rawToken == store.createdTokenHash {
		t.Fatal("expected raw token in URL distinct from stored SHA-256 hash")
	}
	if auth.HashVerificationToken(rawToken) != store.createdTokenHash {
		t.Fatal("stored token hash does not match SHA-256 of emailed token")
	}
}

func TestRegisterDuplicateReturns409Conflict(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{
		{name: "duplicate username", err: repository.ErrDuplicateUsername},
		{name: "duplicate email", err: repository.ErrDuplicateEmail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &stubAuthStore{createErr: tc.err}
			mailer := &stubEmailSender{}
			tokens := auth.NewTokenManager("test-secret", time.Hour)
			authSvc := service.NewAuthService(store, tokens, mailer, "http://localhost:5173", 24*time.Hour)
			h := NewAuthHandler(authSvc)

			req := httptest.NewRequest(http.MethodPost, "/api/auth/register", strings.NewReader(`{
				"username":"newuser",
				"email":"new@example.com",
				"password":"password123"
			}`))
			rec := httptest.NewRecorder()
			h.Register(rec, req)

			if rec.Code != http.StatusConflict {
				t.Fatalf("got status %d, want 409 (%s)", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestLoginRequiresVerifiedEmail(t *testing.T) {
	hash, err := auth.HashPassword("password123")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	store := &stubAuthStore{
		userByEmail: &model.UserAuth{
			UserID:          1,
			Username:        "admin_demo",
			Email:           "admin@example.com",
			PasswordHash:    hash,
			Role:            model.RoleAdmin,
			IsActive:        true,
			IsEmailVerified: false,
		},
	}
	mailer := &stubEmailSender{}
	tokens := auth.NewTokenManager("test-secret", time.Hour)
	authSvc := service.NewAuthService(store, tokens, mailer, "http://localhost:5173", 24*time.Hour)
	h := NewAuthHandler(authSvc)

	// Unverified email -> 403 email_not_verified
	unverReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{
		"email":"admin@example.com",
		"password":"password123"
	}`))
	unverRec := httptest.NewRecorder()
	h.Login(unverRec, unverReq)
	if unverRec.Code != http.StatusForbidden {
		t.Fatalf("unverified login: got status %d, want 403 (%s)", unverRec.Code, unverRec.Body.String())
	}
	var env response.ErrorEnvelope
	if err := json.Unmarshal(unverRec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if env.Error.Code != "email_not_verified" {
		t.Fatalf("got error code %q, want email_not_verified", env.Error.Code)
	}

	// Verified email -> 200
	store.userByEmail.IsEmailVerified = true
	okReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{
		"email":"admin@example.com",
		"password":"password123"
	}`))
	okRec := httptest.NewRecorder()
	h.Login(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("verified login: got status %d, want 200 (%s)", okRec.Code, okRec.Body.String())
	}
}

func TestVerifyEmailAndResendVerification(t *testing.T) {
	store := &stubAuthStore{
		userByEmail: &model.UserAuth{
			UserID:          101,
			Username:        "newuser",
			Email:           "new@example.com",
			Role:            model.RoleUser,
			IsActive:        true,
			IsEmailVerified: false,
		},
	}
	mailer := &stubEmailSender{}
	tokens := auth.NewTokenManager("test-secret", time.Hour)
	authSvc := service.NewAuthService(store, tokens, mailer, "http://localhost:5173", 24*time.Hour)
	h := NewAuthHandler(authSvc)

	// Verify email succeeds
	verReq := httptest.NewRequest(http.MethodPost, "/api/auth/verify-email", strings.NewReader(`{"token":"raw-token-123"}`))
	verRec := httptest.NewRecorder()
	h.VerifyEmail(verRec, verReq)
	if verRec.Code != http.StatusOK {
		t.Fatalf("verify email: got status %d, want 200 (%s)", verRec.Code, verRec.Body.String())
	}
	if store.consumedHash != auth.HashVerificationToken("raw-token-123") {
		t.Fatalf("consumed hash mismatch: got %q", store.consumedHash)
	}

	// GET verify-email returns HTML success in browser
	getReq := httptest.NewRequest(http.MethodGet, "/api/auth/verify-email?token=raw-token-123", nil)
	getRec := httptest.NewRecorder()
	h.VerifyEmail(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET verify email: got status %d, want 200 (%s)", getRec.Code, getRec.Body.String())
	}
	if !strings.Contains(getRec.Header().Get("Content-Type"), "text/html") || !strings.Contains(getRec.Body.String(), "Email Verified") {
		t.Fatalf("expected HTML success page, got Content-Type=%q body=%s", getRec.Header().Get("Content-Type"), getRec.Body.String())
	}

	// Expired token returns 400
	store.consumeErr = repository.ErrVerificationTokenExpired
	expReq := httptest.NewRequest(http.MethodPost, "/api/auth/verify-email", strings.NewReader(`{"token":"raw-token-123"}`))
	expRec := httptest.NewRecorder()
	h.VerifyEmail(expRec, expReq)
	if expRec.Code != http.StatusBadRequest {
		t.Fatalf("expired token: got status %d, want 400", expRec.Code)
	}

	// Resend verification invalidates old tokens and sends a new email
	resReq := httptest.NewRequest(http.MethodPost, "/api/auth/resend-verification", strings.NewReader(`{"email":"new@example.com"}`))
	resRec := httptest.NewRecorder()
	h.ResendVerification(resRec, resReq)
	if resRec.Code != http.StatusOK {
		t.Fatalf("resend verification: got status %d, want 200 (%s)", resRec.Code, resRec.Body.String())
	}
	if store.invalidatedFor != 101 {
		t.Fatalf("expected old tokens invalidated for user 101, got %d", store.invalidatedFor)
	}
	if mailer.sendCount != 1 {
		t.Fatalf("expected resend email count 1, got %d", mailer.sendCount)
	}
}

package handler

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"

	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
	"github.com/NoranAhmeddd/code-it/backend/internal/service"
)

// AuthUseCase defines the registration, login, and email verification use cases.
type AuthUseCase interface {
	Register(ctx context.Context, req model.RegisterRequest) (*model.AuthUser, error)
	Login(ctx context.Context, req model.LoginRequest) (*model.AuthResponse, error)
	VerifyEmail(ctx context.Context, rawToken string) error
	ResendVerification(ctx context.Context, email string) (string, error)
}

type AuthHandler struct {
	auth AuthUseCase
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: authService}
}

func NewAuthHandlerWithService(authService AuthUseCase) *AuthHandler {
	return &AuthHandler{auth: authService}
}

// Register handles public user registration and always assigns the existing 'User' role.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Invalid registration payload")
		return
	}

	user, err := h.auth.Register(r.Context(), req)
	if err != nil {
		response.FromError(w, "register user", err)
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{
		"user": user,
	})
}

// Login authenticates a user by email and password and returns a JWT access token.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Invalid login payload")
		return
	}

	resp, err := h.auth.Login(r.Context(), req)
	if err != nil {
		response.FromError(w, "authenticate user", err)
		return
	}

	response.JSON(w, http.StatusOK, resp)
}

func writeVerificationHTML(w http.ResponseWriter, status int, title, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(
		w,
		`<!DOCTYPE html><html><head><meta charset="utf-8"><title>%s</title></head><body style="font-family:sans-serif;max-width:520px;margin:48px auto;padding:24px;"><h2>%s</h2><p>%s</p></body></html>`,
		html.EscapeString(title),
		html.EscapeString(title),
		html.EscapeString(message),
	)
}

// VerifyEmail verifies a user's email address using a single-use verification token.
func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		token := r.URL.Query().Get("token")
		if err := h.auth.VerifyEmail(r.Context(), token); err != nil {
			status := http.StatusInternalServerError
			msg := "Email verification failed. Please request a new verification link."
			var appErr *response.AppError
			if errors.As(err, &appErr) {
				status = appErr.Status
				msg = appErr.Message
			}
			writeVerificationHTML(w, status, "Email Verification Failed", msg)
			return
		}
		writeVerificationHTML(w, http.StatusOK, "Email Verified", "Your email has been verified successfully. You can now log in.")
		return
	}

	var req model.VerifyEmailRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Invalid verification payload")
		return
	}

	if err := h.auth.VerifyEmail(r.Context(), req.Token); err != nil {
		response.FromError(w, "verify email", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"message": "Email verified successfully",
	})
}

// ResendVerification issues a new verification token and sends a fresh email via Resend.
func (h *AuthHandler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	var req model.ResendVerificationRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Invalid resend verification payload")
		return
	}

	msg, err := h.auth.ResendVerification(r.Context(), req.Email)
	if err != nil {
		response.FromError(w, "resend verification email", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"message": msg,
	})
}

// Me returns the currently authenticated user and their database role.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{
		"user": user,
	})
}

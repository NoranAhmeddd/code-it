package model

import (
	"strings"
	"time"
)

const (
	RoleUser  = "User"
	RoleAdmin = "Admin"
)

// RolesEqual compares two role names consistently and case-insensitively.
func RolesEqual(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// IsAdmin reports whether role represents the Admin role (case-insensitive).
func IsAdmin(role string) bool {
	return RolesEqual(role, RoleAdmin)
}

// IsUser reports whether role represents the User role (case-insensitive).
func IsUser(role string) bool {
	return RolesEqual(role, RoleUser)
}

type RegisterRequest struct {
	Username    string  `json:"username"`
	Email       string  `json:"email"`
	Password    string  `json:"password"`
	DisplayName *string `json:"display_name,omitempty"`
}

type LoginRequest struct {
	Identifier string `json:"identifier"`
	Username   string `json:"username"`
	Email      string `json:"email"`
	Password   string `json:"password"`
}

type AuthUser struct {
	UserID          int64   `json:"user_id"`
	Username        string  `json:"username"`
	Email           string  `json:"email"`
	DisplayName     *string `json:"display_name,omitempty"`
	Role            string  `json:"role"`
	IsActive        bool    `json:"is_active"`
	IsEmailVerified bool    `json:"is_email_verified"`
	Rating          int     `json:"rating"`
	MaxRating       int     `json:"max_rating"`
}

type AuthResponse struct {
	Token string   `json:"token"`
	User  AuthUser `json:"user"`
}

// UserAuth holds authentication details retrieved from SQL Server, including the password hash and role name.
type UserAuth struct {
	UserID          int64   `json:"user_id"`
	Username        string  `json:"username"`
	Email           string  `json:"email"`
	DisplayName     *string `json:"display_name,omitempty"`
	PasswordHash    string  `json:"-"`
	Role            string  `json:"role"`
	IsActive        bool    `json:"is_active"`
	IsEmailVerified bool    `json:"is_email_verified"`
	Rating          int     `json:"rating"`
	MaxRating       int     `json:"max_rating"`
}

type VerifyEmailRequest struct {
	Token string `json:"token"`
}

type ResendVerificationRequest struct {
	Email string `json:"email"`
}

// EmailVerificationToken represents a persisted SHA-256 hashed verification token in dbo.email_verification_tokens.
type EmailVerificationToken struct {
	TokenID   int64      `json:"token_id"`
	UserID    int64      `json:"user_id"`
	TokenHash string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

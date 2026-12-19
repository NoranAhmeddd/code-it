package handler

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
	"github.com/gin-gonic/gin"
	mssql "github.com/microsoft/go-mssqldb"
)

var (
	usernamePattern    = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{2,49}$`)
	countryCodePattern = regexp.MustCompile(`^[A-Za-z]{2,5}$`)
)

// UserProfileStore defines the repository operations needed by ProfileHandler.
type UserProfileStore interface {
	GetUserProfile(ctx context.Context, username string) (*model.UserProfileResponse, error)
	UpdateUserProfile(ctx context.Context, currentUsername string, req model.UpdateUserProfileRequest) (*model.UserProfileResponse, error)
}

// ProfileHandler handles user profile retrieval and updates using Gin.
type ProfileHandler struct {
	store UserProfileStore
}

func NewProfileHandler(repo *repository.UserRepository) *ProfileHandler {
	return &ProfileHandler{store: repo}
}

func NewProfileHandlerWithStore(store UserProfileStore) *ProfileHandler {
	return &ProfileHandler{store: store}
}

// GetProfile retrieves a user's profile by the :username route parameter.
func (h *ProfileHandler) GetProfile(c *gin.Context) {
	username := strings.TrimSpace(c.Param("username"))
	if username == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Username is required")
		return
	}
	h.getProfileByUsername(c, username)
}

// GetMyProfile retrieves the currently authenticated user's profile.
func (h *ProfileHandler) GetMyProfile(c *gin.Context) {
	username := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if username == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	h.getProfileByUsername(c, username)
}

func (h *ProfileHandler) getProfileByUsername(c *gin.Context, username string) {
	if h.store == nil {
		handleGinRepoError(c, "retrieve user profile", "User profile not found", repository.ErrNilDB)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	profile, err := h.store.GetUserProfile(ctx, username)
	if err != nil {
		handleGinRepoError(c, "retrieve user profile", "User profile not found", err)
		return
	}

	c.JSON(http.StatusOK, profile)
}

// UpdateProfile updates the profile of the user specified by :username.
func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	targetUsername := strings.TrimSpace(c.Param("username"))
	if targetUsername == "" {
		ginError(c, http.StatusBadRequest, "invalid_request", "Username is required")
		return
	}
	h.updateProfileByUsername(c, targetUsername)
}

// UpdateMyProfile updates the currently authenticated user's profile.
func (h *ProfileHandler) UpdateMyProfile(c *gin.Context) {
	username := strings.TrimSpace(c.GetString(middleware.ContextUsernameKey))
	if username == "" {
		ginError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return
	}
	h.updateProfileByUsername(c, username)
}

func (h *ProfileHandler) updateProfileByUsername(c *gin.Context, targetUsername string) {
	if h.store == nil {
		handleGinRepoError(c, "update user profile", "User profile not found", repository.ErrNilDB)
		return
	}

	var req model.UpdateUserProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginError(c, http.StatusBadRequest, "invalid_request", "Invalid JSON request body")
		return
	}

	if err := ValidateUpdateProfileRequest(&req); err != nil {
		var appErr *response.AppError
		if errors.As(err, &appErr) {
			ginError(c, appErr.Status, appErr.Code, appErr.Message)
			return
		}
		ginError(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	updated, err := h.store.UpdateUserProfile(ctx, targetUsername, req)
	if err != nil {
		handleGinRepoError(c, "update user profile", "User profile not found", err)
		return
	}

	c.JSON(http.StatusOK, updated)
}

// ValidateUpdateProfileRequest validates and normalizes user profile update fields.
func ValidateUpdateProfileRequest(req *model.UpdateUserProfileRequest) error {
	if req == nil {
		return response.NewAppError(http.StatusBadRequest, "validation_error", "Profile payload is required", nil)
	}

	hasField := false

	req.Username = strings.TrimSpace(req.Username)
	if req.Username != "" {
		hasField = true
		if !usernamePattern.MatchString(req.Username) {
			return response.NewAppError(
				http.StatusBadRequest,
				"validation_error",
				"Username must be 3-50 characters, start with a letter or digit, and contain only letters, numbers, underscores, dots, or hyphens",
				nil,
			)
		}
	}

	req.Email = strings.TrimSpace(req.Email)
	if req.Email != "" {
		hasField = true
		if utf8.RuneCountInString(req.Email) > 255 {
			return response.NewAppError(http.StatusBadRequest, "validation_error", "Email must not exceed 255 characters", nil)
		}
		addr, err := mail.ParseAddress(req.Email)
		if err != nil || addr.Address != req.Email {
			return response.NewAppError(http.StatusBadRequest, "validation_error", "Email must be a valid email address", nil)
		}
	}

	if req.DisplayName != nil {
		hasField = true
		trimmed := strings.TrimSpace(*req.DisplayName)
		n := utf8.RuneCountInString(trimmed)
		if n < 1 || n > 100 {
			return response.NewAppError(http.StatusBadRequest, "validation_error", "Display name must be between 1 and 100 characters", nil)
		}
		if containsControlChars(trimmed) {
			return response.NewAppError(http.StatusBadRequest, "validation_error", "Display name contains invalid control characters", nil)
		}
		req.DisplayName = &trimmed
	}

	if req.Bio != nil {
		hasField = true
		trimmed := strings.TrimSpace(*req.Bio)
		if utf8.RuneCountInString(trimmed) > 1000 {
			return response.NewAppError(http.StatusBadRequest, "validation_error", "Bio must not exceed 1000 characters", nil)
		}
		if strings.ContainsRune(trimmed, '\x00') {
			return response.NewAppError(http.StatusBadRequest, "validation_error", "Bio contains invalid characters", nil)
		}
		req.Bio = &trimmed
	}

	if req.AvatarURL != nil {
		hasField = true
		trimmed := strings.TrimSpace(*req.AvatarURL)
		if trimmed != "" {
			if strings.HasPrefix(strings.ToLower(trimmed), "data:image/") {
				if len(trimmed) > 512*1024 {
					return response.NewAppError(http.StatusBadRequest, "validation_error", "Uploaded avatar image must not exceed 512 KB", nil)
				}
			} else {
				if len(trimmed) > 2048 {
					return response.NewAppError(http.StatusBadRequest, "validation_error", "Avatar URL must not exceed 2048 characters", nil)
				}
				parsed, err := url.ParseRequestURI(trimmed)
				if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
					return response.NewAppError(http.StatusBadRequest, "validation_error", "Avatar URL must be a valid http or https URL", nil)
				}
			}
		}
		req.AvatarURL = &trimmed
	}

	if req.CountryCode != nil {
		hasField = true
		trimmed := strings.ToUpper(strings.TrimSpace(*req.CountryCode))
		if trimmed != "" && !countryCodePattern.MatchString(trimmed) {
			return response.NewAppError(http.StatusBadRequest, "validation_error", "Country code must be 2 to 5 letters", nil)
		}
		req.CountryCode = &trimmed
	}

	if req.University != nil {
		hasField = true
		trimmed := strings.TrimSpace(*req.University)
		if utf8.RuneCountInString(trimmed) > 150 {
			return response.NewAppError(http.StatusBadRequest, "validation_error", "University must not exceed 150 characters", nil)
		}
		if containsControlChars(trimmed) {
			return response.NewAppError(http.StatusBadRequest, "validation_error", "University contains invalid control characters", nil)
		}
		req.University = &trimmed
	}

	if req.HideFriendsAdded != nil || req.HideWhoAddedMe != nil {
		hasField = true
	}

	if !hasField {
		return response.NewAppError(http.StatusBadRequest, "validation_error", "At least one profile field must be provided", nil)
	}

	return nil
}

func containsControlChars(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func ginError(c *gin.Context, status int, code, message string) {
	c.JSON(status, response.ErrorEnvelope{
		Error: response.ErrorBody{
			Code:    code,
			Message: message,
		},
	})
}

func handleGinRepoError(c *gin.Context, action, notFoundMsg string, err error) {
	if errors.Is(err, repository.ErrNilDB) {
		ginError(c, http.StatusServiceUnavailable, "database_unavailable", "Database connection is not configured")
		return
	}
	if errors.Is(err, repository.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
		ginError(c, http.StatusNotFound, "not_found", notFoundMsg)
		return
	}
	var appErr *response.AppError
	if errors.As(err, &appErr) {
		ginError(c, appErr.Status, appErr.Code, appErr.Message)
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		ginError(c, http.StatusGatewayTimeout, "timeout", "Request timed out")
		return
	}
	var sqlErr mssql.Error
	if errors.As(err, &sqlErr) {
		switch sqlErr.Number {
		case 2627, 2601:
			ginError(c, http.StatusConflict, "conflict", "Username or email already exists")
			return
		case 547:
			ginError(c, http.StatusBadRequest, "constraint_violation", "Invalid reference or constraint check failed")
			return
		}
	}
	ginError(c, http.StatusInternalServerError, "internal_error", "Failed to "+action)
}

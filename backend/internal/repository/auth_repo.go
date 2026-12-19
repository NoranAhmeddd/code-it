package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

type AuthUserRecord struct {
	User         model.AuthUser
	PasswordHash string
}

// RegisterUser creates a new user account and always assigns the existing 'User' role from dbo.roles.
func (r *UserRepository) RegisterUser(ctx context.Context, username, email, passwordHash string, displayName *string) (*model.AuthUser, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	var created model.AuthUser
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var roleID int
		var roleName string
		if err := tx.QueryRowContext(ctx, `
			SELECT role_id, role_name
			FROM dbo.roles
			WHERE LOWER(role_name) = LOWER(@p1)
		`, model.RoleUser).Scan(&roleID, &roleName); err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("default role %q not found in dbo.roles", model.RoleUser)
			}
			return err
		}

		created.Username = strings.TrimSpace(username)
		created.Email = strings.TrimSpace(email)
		created.Role = roleName

		if err := tx.QueryRowContext(ctx, `
			INSERT INTO dbo.users (role_id, username, email, password_hash, is_active, rating, max_rating)
			OUTPUT INSERTED.user_id, INSERTED.is_active, INSERTED.rating, INSERTED.max_rating
			VALUES (@p1, @p2, @p3, @p4, 1, 0, 0)
		`, roleID, created.Username, created.Email, passwordHash).Scan(
			&created.UserID, &created.IsActive, &created.Rating, &created.MaxRating,
		); err != nil {
			return err
		}

		var cleanDisplayName *string
		if displayName != nil {
			trimmed := strings.TrimSpace(*displayName)
			if trimmed != "" {
				cleanDisplayName = &trimmed
			}
		}
		created.DisplayName = cleanDisplayName

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO dbo.user_profiles (user_id, display_name)
			VALUES (@p1, @p2)
		`, created.UserID, cleanDisplayName); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &created, nil
}

// GetAuthUserByIdentifier retrieves a user and their actual role from SQL Server by username or email.
func (r *UserRepository) GetAuthUserByIdentifier(ctx context.Context, identifier string) (*AuthUserRecord, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	clean := strings.TrimSpace(identifier)
	if clean == "" {
		return nil, ErrNotFound
	}

	var rec AuthUserRecord
	var displayName sql.NullString

	err := r.db.QueryRowContext(ctx, `
		SELECT u.user_id, u.username, u.email, up.display_name, r.role_name,
		       u.is_active, u.is_email_verified, u.rating, u.max_rating, u.password_hash
		FROM dbo.users u
		INNER JOIN dbo.roles r ON r.role_id = u.role_id
		LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		WHERE LOWER(u.username) = LOWER(@p1) OR LOWER(u.email) = LOWER(@p1)
	`, clean).Scan(
		&rec.User.UserID, &rec.User.Username, &rec.User.Email, &displayName, &rec.User.Role,
		&rec.User.IsActive, &rec.User.IsEmailVerified, &rec.User.Rating, &rec.User.MaxRating, &rec.PasswordHash,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	rec.User.DisplayName = nullStrToPtr(displayName)
	return &rec, nil
}

// GetAuthUserByID retrieves a user and their actual role from SQL Server by user_id.
func (r *UserRepository) GetAuthUserByID(ctx context.Context, userID int64) (*model.AuthUser, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	var u model.AuthUser
	var displayName sql.NullString

	err := r.db.QueryRowContext(ctx, `
		SELECT u.user_id, u.username, u.email, up.display_name, r.role_name,
		       u.is_active, u.is_email_verified, u.rating, u.max_rating
		FROM dbo.users u
		INNER JOIN dbo.roles r ON r.role_id = u.role_id
		LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		WHERE u.user_id = @p1
	`, userID).Scan(
		&u.UserID, &u.Username, &u.Email, &displayName, &u.Role,
		&u.IsActive, &u.IsEmailVerified, &u.Rating, &u.MaxRating,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	u.DisplayName = nullStrToPtr(displayName)
	return &u, nil
}

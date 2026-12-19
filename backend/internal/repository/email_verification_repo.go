package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

var (
	ErrVerificationTokenExpired = errors.New("verification token has expired")
	ErrVerificationTokenUsed    = errors.New("verification token has already been used")
)

// CreateEmailVerificationToken stores a SHA-256 hashed verification token for a user.
func (r *UserRepository) CreateEmailVerificationToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) (*model.EmailVerificationToken, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	cleanHash := strings.TrimSpace(tokenHash)
	if userID <= 0 || cleanHash == "" {
		return nil, fmt.Errorf("userID and tokenHash are required")
	}

	var rec model.EmailVerificationToken
	var usedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, `
		INSERT INTO dbo.email_verification_tokens (user_id, token_hash, expires_at)
		OUTPUT INSERTED.token_id, INSERTED.user_id, INSERTED.token_hash,
		       INSERTED.expires_at, INSERTED.used_at, INSERTED.created_at
		VALUES (@p1, @p2, @p3)
	`, userID, cleanHash, expiresAt.UTC()).Scan(
		&rec.TokenID, &rec.UserID, &rec.TokenHash,
		&rec.ExpiresAt, &usedAt, &rec.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if usedAt.Valid {
		t := usedAt.Time.UTC()
		rec.UsedAt = &t
	}
	return &rec, nil
}

// GetEmailVerificationTokenByHash retrieves a verification token record by its SHA-256 hash.
func (r *UserRepository) GetEmailVerificationTokenByHash(ctx context.Context, tokenHash string) (*model.EmailVerificationToken, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	cleanHash := strings.TrimSpace(tokenHash)
	if cleanHash == "" {
		return nil, ErrNotFound
	}

	var rec model.EmailVerificationToken
	var usedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, `
		SELECT token_id, user_id, token_hash, expires_at, used_at, created_at
		FROM dbo.email_verification_tokens
		WHERE token_hash = @p1
	`, cleanHash).Scan(
		&rec.TokenID, &rec.UserID, &rec.TokenHash,
		&rec.ExpiresAt, &usedAt, &rec.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if usedAt.Valid {
		t := usedAt.Time.UTC()
		rec.UsedAt = &t
	}
	return &rec, nil
}

// ConsumeEmailVerificationToken atomically validates, marks used, and verifies the user's email.
// Tokens are single-use and must not be expired.
func (r *UserRepository) ConsumeEmailVerificationToken(ctx context.Context, tokenHash string) (int64, error) {
	if r == nil || r.db == nil {
		return 0, ErrNilDB
	}
	cleanHash := strings.TrimSpace(tokenHash)
	if cleanHash == "" {
		return 0, ErrNotFound
	}

	var verifiedUserID int64
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var tokenID, userID int64
		var expiresAt time.Time
		var usedAt sql.NullTime

		err := tx.QueryRowContext(ctx, `
			SELECT token_id, user_id, expires_at, used_at
			FROM dbo.email_verification_tokens WITH (UPDLOCK, HOLDLOCK)
			WHERE token_hash = @p1
		`, cleanHash).Scan(&tokenID, &userID, &expiresAt, &usedAt)
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		if err != nil {
			return err
		}

		if usedAt.Valid {
			return ErrVerificationTokenUsed
		}
		if !expiresAt.UTC().After(time.Now().UTC()) {
			return ErrVerificationTokenExpired
		}

		res, err := tx.ExecContext(ctx, `
			UPDATE dbo.email_verification_tokens
			SET used_at = SYSUTCDATETIME()
			WHERE token_id = @p1
			  AND used_at IS NULL
			  AND expires_at > SYSUTCDATETIME()
		`, tokenID)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrVerificationTokenUsed
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE dbo.users
			SET is_email_verified = 1, updated_at = SYSDATETIMEOFFSET()
			WHERE user_id = @p1
		`, userID); err != nil {
			return err
		}

		verifiedUserID = userID
		return nil
	})
	if err != nil {
		return 0, err
	}
	return verifiedUserID, nil
}

// InvalidateUserEmailVerificationTokens marks all unused verification tokens for a user as used.
func (r *UserRepository) InvalidateUserEmailVerificationTokens(ctx context.Context, userID int64) error {
	if r == nil || r.db == nil {
		return ErrNilDB
	}
	if userID <= 0 {
		return fmt.Errorf("invalid user id")
	}

	_, err := r.db.ExecContext(ctx, `
		UPDATE dbo.email_verification_tokens
		SET used_at = SYSUTCDATETIME()
		WHERE user_id = @p1 AND used_at IS NULL
	`, userID)
	return err
}

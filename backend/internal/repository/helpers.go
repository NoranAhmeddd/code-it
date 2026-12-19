package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

// Shared repository sentinel errors.
var (
    ErrNotFound            = errors.New("record not found")
    ErrNilDB               = errors.New("database handle is nil")
    ErrForbidden           = errors.New("forbidden")
    ErrUnsupportedLanguage = errors.New("unsupported programming language")
    ErrNoTestCases         = errors.New("problem has no test cases")
)

type dbQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// PingDB verifies SQL Server connectivity with a lightweight query.
func PingDB(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return ErrNilDB
	}
	if err := db.PingContext(ctx); err != nil {
		return err
	}
	var one int
	return db.QueryRowContext(ctx, `SELECT 1`).Scan(&one)
}

// WithTx executes fn inside a SQL Server transaction with panic-safe rollback.
func WithTx(ctx context.Context, db *sql.DB, fn func(tx *sql.Tx) error) (err error) {
	if db == nil {
		return ErrNilDB
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	err = fn(tx)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func resolveUserID(ctx context.Context, q dbQuerier, username string) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT user_id FROM dbo.users WHERE username = @p1`, username).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func resolveProblemID(ctx context.Context, q dbQuerier, idOrCode string) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `
		SELECT TOP 1 problem_id
		FROM dbo.problems
		WHERE problem_code = @p1 OR slug = @p1 OR problem_id = TRY_CAST(@p1 AS BIGINT)
	`, idOrCode).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func resolveContestID(ctx context.Context, q dbQuerier, idOrCode string) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `
		SELECT TOP 1 contest_id
		FROM dbo.contests
		WHERE contest_code = @p1 OR contest_id = TRY_CAST(@p1 AS BIGINT)
	`, idOrCode).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func ensureTagID(ctx context.Context, tx *sql.Tx, tagName string) (int, error) {
	clean := strings.TrimSpace(tagName)
	if clean == "" {
		return 0, fmt.Errorf("empty tag name")
	}
	var id int
	err := tx.QueryRowContext(ctx, `SELECT tag_id FROM dbo.tags WHERE tag_name = @p1`, clean).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO dbo.tags (tag_name)
		OUTPUT INSERTED.tag_id
		VALUES (@p1)
	`, clean).Scan(&id)
	return id, err
}

func slugify(s string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return fmt.Sprintf("item-%d", time.Now().Unix())
	}
	return out
}

func formatTimeISO(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func nullTimeToPtr(nt sql.NullTime) *string {
	if !nt.Valid {
		return nil
	}
	s := nt.Time.UTC().Format(time.RFC3339)
	return &s
}

func nullStrToPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	s := ns.String
	return &s
}

func nullInt64ToPtr(ni sql.NullInt64) *int64 {
	if !ni.Valid {
		return nil
	}
	v := ni.Int64
	return &v
}

func nullIntPtr(ni sql.NullInt64) *int {
	if !ni.Valid {
		return nil
	}
	v := int(ni.Int64)
	return &v
}

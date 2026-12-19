package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

type SubmissionRepository struct {
	db *sql.DB
}

func NewSubmissionRepository(db *sql.DB) *SubmissionRepository {
	return &SubmissionRepository{db: db}
}

func (r *SubmissionRepository) GetLanguages(ctx context.Context) ([]model.ProgrammingLanguage, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT language_id, language_name, language_version, compiler_command, is_enabled
		FROM dbo.programming_languages
		WHERE is_enabled = 1
		ORDER BY language_id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	langs := make([]model.ProgrammingLanguage, 0)
	for rows.Next() {
		var l model.ProgrammingLanguage
		var cmd sql.NullString
		if err := rows.Scan(&l.LanguageID, &l.LanguageName, &l.LanguageVersion, &cmd, &l.IsEnabled); err != nil {
			return nil, err
		}
		l.CompilerCommand = nullStrToPtr(cmd)
		langs = append(langs, l)
	}
	return langs, rows.Err()
}

func (r *SubmissionRepository) GetSubmissions(ctx context.Context, username, problemCodeOrID, contestCodeOrID string) ([]model.Submission, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	query := `
		SELECT
			s.submission_id,
			s.user_id,
			u.username,
			s.problem_id,
			p.problem_code,
			p.title,
			s.contest_id,
			c.contest_code,
			s.language_id,
			pl.language_name,
			s.source_code,
			s.verdict,
			s.execution_time_ms,
			s.memory_used_kb,
			s.passed_test_cases,
			s.total_test_cases,
			s.submitted_at,
			s.judged_at
		FROM dbo.submissions s
		INNER JOIN dbo.users u ON u.user_id = s.user_id
		INNER JOIN dbo.problems p ON p.problem_id = s.problem_id
		INNER JOIN dbo.programming_languages pl ON pl.language_id = s.language_id
		LEFT JOIN dbo.contests c ON c.contest_id = s.contest_id
		WHERE (@p1 = '' OR u.username = @p1)
		  AND (@p2 = '' OR p.problem_code = @p2 OR p.slug = @p2 OR p.problem_id = TRY_CAST(@p2 AS BIGINT))
		  AND (@p3 = '' OR c.contest_code = @p3 OR c.contest_id = TRY_CAST(@p3 AS BIGINT))
		ORDER BY s.submitted_at DESC, s.submission_id DESC;
	`

	rows, err := r.db.QueryContext(ctx, query,
		strings.TrimSpace(username),
		strings.TrimSpace(problemCodeOrID),
		strings.TrimSpace(contestCodeOrID),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subs := make([]model.Submission, 0)
	for rows.Next() {
		var s model.Submission
		var contestID, execTime, memKB sql.NullInt64
		var contestCode sql.NullString
		var submittedAt time.Time
		var judgedAt sql.NullTime

		if err := rows.Scan(
			&s.SubmissionID, &s.UserID, &s.Username, &s.ProblemID, &s.ProblemCode, &s.ProblemTitle,
			&contestID, &contestCode, &s.LanguageID, &s.Language, &s.SourceCode, &s.Verdict,
			&execTime, &memKB, &s.PassedTestCases, &s.TotalTestCases, &submittedAt, &judgedAt,
		); err != nil {
			return nil, err
		}

		s.ContestID = nullInt64ToPtr(contestID)
		s.ContestCode = nullStrToPtr(contestCode)
		s.ExecutionTimeMS = nullIntPtr(execTime)
		s.MemoryUsedKB = nullInt64ToPtr(memKB)
		s.SubmittedAt = formatTimeISO(submittedAt)
		s.JudgedAt = nullTimeToPtr(judgedAt)
		subs = append(subs, s)
	}
	return subs, rows.Err()
}

func (r *SubmissionRepository) CreateSubmission(ctx context.Context, req model.CreateSubmissionRequest) (*model.Submission, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	userID, err := resolveUserID(ctx, tx, req.Username)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}
	problemIdentifier := req.ProblemCode
	if req.ProblemID != nil {
		problemIdentifier = strconv.FormatInt(*req.ProblemID, 10)
	}
	problemID, err := resolveProblemID(ctx, tx, problemIdentifier)
	if err != nil {
		return nil, fmt.Errorf("problem not found: %w", err)
	}

	var contestIDPtr *int64
	if req.ContestCode != nil && strings.TrimSpace(*req.ContestCode) != "" {
		cid, err := resolveContestID(ctx, tx, strings.TrimSpace(*req.ContestCode))
		if err == nil {
			contestIDPtr = &cid
		}
	}

	var langID int
	err = tx.QueryRowContext(ctx, `
		SELECT TOP 1 language_id
		FROM dbo.programming_languages
		WHERE LOWER(language_name) = LOWER(@p1) AND is_enabled = 1
	`, strings.TrimSpace(req.Language)).Scan(&langID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUnsupportedLanguage
	}
	if err != nil {
		return nil, err
	}

	var totalTests int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.test_cases WHERE problem_id = @p1`, problemID).Scan(&totalTests); err != nil {
		return nil, fmt.Errorf("count problem test cases: %w", err)
	}
	if totalTests == 0 {
		return nil, ErrNoTestCases
	}

	var subID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO dbo.submissions (
			user_id, problem_id, contest_id, language_id, source_code, verdict, total_test_cases
		)
		OUTPUT INSERTED.submission_id
		VALUES (@p1, @p2, @p3, @p4, @p5, 'QUEUE', @p6)
	`, userID, problemID, contestIDPtr, langID, req.SourceCode, totalTests).Scan(&subID)
	if err != nil {
		return nil, err
	}

	// Track attempt in user_problem_progress and user_daily_activity
	_, err = tx.ExecContext(ctx, `
		IF EXISTS (SELECT 1 FROM dbo.user_problem_progress WHERE user_id = @p1 AND problem_id = @p2)
			UPDATE dbo.user_problem_progress
			SET attempt_count = attempt_count + 1, last_attempt_at = SYSDATETIMEOFFSET()
			WHERE user_id = @p1 AND problem_id = @p2;
		ELSE
			INSERT INTO dbo.user_problem_progress (user_id, problem_id, attempt_count, is_solved, last_attempt_at)
			VALUES (@p1, @p2, 1, 0, SYSDATETIMEOFFSET());
	`, userID, problemID)
	if err != nil {
		return nil, err
	}

	_, err = tx.ExecContext(ctx, `
		DECLARE @today DATE = CAST(SYSUTCDATETIME() AS DATE);
		IF EXISTS (SELECT 1 FROM dbo.user_daily_activity WHERE user_id = @p1 AND activity_date = @today)
			UPDATE dbo.user_daily_activity
			SET submission_count = submission_count + 1
			WHERE user_id = @p1 AND activity_date = @today;
		ELSE
			INSERT INTO dbo.user_daily_activity (user_id, activity_date, submission_count)
			VALUES (@p1, @today, 1);
	`, userID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	list, err := r.GetSubmissions(ctx, req.Username, req.ProblemCode, "")
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].SubmissionID == subID {
			return &list[i], nil
		}
	}
	return nil, sql.ErrNoRows
}

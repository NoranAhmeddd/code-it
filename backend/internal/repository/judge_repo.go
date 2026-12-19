package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

// RecordJudgedSubmission updates a submission's judged verdict and metrics atomically,
// syncs user problem progress & daily activity, and ensures contest participation exists if contest-scoped.
func (r *SubmissionRepository) RecordJudgedSubmission(
	ctx context.Context,
	submissionID int64,
	req model.JudgeSubmissionRequest,
) (*model.Submission, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	verdict := strings.ToUpper(strings.TrimSpace(req.Verdict))
	if verdict == "" {
		return nil, fmt.Errorf("verdict is required")
	}
	if req.PassedTestCases < 0 || req.TotalTestCases < req.PassedTestCases {
		return nil, fmt.Errorf("invalid test case counts: passed=%d total=%d", req.PassedTestCases, req.TotalTestCases)
	}

	judgedAt := time.Now().UTC()
	if req.JudgedAt != nil && strings.TrimSpace(*req.JudgedAt) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(*req.JudgedAt))
		if err != nil {
			return nil, fmt.Errorf("invalid judged_at timestamp: %w", err)
		}
		judgedAt = parsed.UTC()
	}

	var updated *model.Submission
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var userID, problemID int64
		var contestID sql.NullInt64
		var prevVerdict string

		err := tx.QueryRowContext(ctx, `
			SELECT user_id, problem_id, contest_id, verdict
			FROM dbo.submissions WITH (UPDLOCK, HOLDLOCK)
			WHERE submission_id = @p1
		`, submissionID).Scan(&userID, &problemID, &contestID, &prevVerdict)
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		if err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE dbo.submissions
			SET verdict = @p1,
			    execution_time_ms = @p2,
			    memory_used_kb = @p3,
			    passed_test_cases = @p4,
			    total_test_cases = @p5,
			    judged_at = @p6
			WHERE submission_id = @p7
		`, verdict, req.ExecutionTimeMS, req.MemoryUsedKB, req.PassedTestCases, req.TotalTestCases, judgedAt, submissionID); err != nil {
			return err
		}

		// Ensure contest participant row exists when a judged submission belongs to a contest.
		if contestID.Valid {
			if _, err := tx.ExecContext(ctx, `
				IF NOT EXISTS (SELECT 1 FROM dbo.contest_participants WHERE contest_id = @p1 AND user_id = @p2)
					INSERT INTO dbo.contest_participants (contest_id, user_id) VALUES (@p1, @p2);
			`, contestID.Int64, userID); err != nil {
				return err
			}
		}

		// Sync solved status and daily activity when transitioning to AC.
		if verdict == "AC" && prevVerdict != "AC" {
			var newlySolved int
			if err := tx.QueryRowContext(ctx, `
				DECLARE @newly_solved INT = 0;
				IF EXISTS (SELECT 1 FROM dbo.user_problem_progress WHERE user_id = @p1 AND problem_id = @p2)
				BEGIN
					SELECT @newly_solved = CASE WHEN is_solved = 0 THEN 1 ELSE 0 END
					FROM dbo.user_problem_progress
					WHERE user_id = @p1 AND problem_id = @p2;

					UPDATE dbo.user_problem_progress
					SET is_solved = 1,
					    first_solved_at = ISNULL(first_solved_at, @p3),
					    last_attempt_at = ISNULL(last_attempt_at, @p3)
					WHERE user_id = @p1 AND problem_id = @p2;
				END
				ELSE
				BEGIN
					SET @newly_solved = 1;
					INSERT INTO dbo.user_problem_progress (user_id, problem_id, attempt_count, is_solved, first_solved_at, last_attempt_at)
					VALUES (@p1, @p2, 1, 1, @p3, @p3);
				END
				SELECT @newly_solved;
			`, userID, problemID, judgedAt).Scan(&newlySolved); err != nil {
				return err
			}

			if _, err := tx.ExecContext(ctx, `
				DECLARE @today DATE = CAST(@p2 AS DATE);
				IF EXISTS (SELECT 1 FROM dbo.user_daily_activity WHERE user_id = @p1 AND activity_date = @today)
					UPDATE dbo.user_daily_activity
					SET accepted_count = accepted_count + 1,
					    problems_solved = problems_solved + @p3
					WHERE user_id = @p1 AND activity_date = @today;
				ELSE
					INSERT INTO dbo.user_daily_activity (user_id, activity_date, submission_count, accepted_count, problems_solved)
					VALUES (@p1, @today, 1, 1, @p3);
			`, userID, judgedAt, newlySolved); err != nil {
				return err
			}
		}

		s, err := r.getSubmissionByIDQuerier(ctx, tx, submissionID)
		if err != nil {
			return err
		}
		updated = s
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// GetSubmissionByID returns a single submission by ID.
func (r *SubmissionRepository) GetSubmissionByID(ctx context.Context, submissionID int64) (*model.Submission, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	return r.getSubmissionByIDQuerier(ctx, r.db, submissionID)
}

func (r *SubmissionRepository) getSubmissionByIDQuerier(ctx context.Context, q dbQuerier, submissionID int64) (*model.Submission, error) {
	var s model.Submission
	var contestID, execTime, memKB sql.NullInt64
	var contestCode sql.NullString
	var submittedAt time.Time
	var judgedAt sql.NullTime

	err := q.QueryRowContext(ctx, `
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
		WHERE s.submission_id = @p1
	`, submissionID).Scan(
		&s.SubmissionID, &s.UserID, &s.Username, &s.ProblemID, &s.ProblemCode, &s.ProblemTitle,
		&contestID, &contestCode, &s.LanguageID, &s.Language, &s.SourceCode, &s.Verdict,
		&execTime, &memKB, &s.PassedTestCases, &s.TotalTestCases, &submittedAt, &judgedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	s.ContestID = nullInt64ToPtr(contestID)
	s.ContestCode = nullStrToPtr(contestCode)
	s.ExecutionTimeMS = nullIntPtr(execTime)
	s.MemoryUsedKB = nullInt64ToPtr(memKB)
	s.SubmittedAt = formatTimeISO(submittedAt)
	s.JudgedAt = nullTimeToPtr(judgedAt)
	return &s, nil
}

// ClaimNextQueuedSubmission atomically claims the oldest QUEUE/PENDING submission for judging
// using row-level locking (UPDLOCK, READPAST, ROWLOCK) and loads its problem limits and test cases.
func (r *SubmissionRepository) ClaimNextQueuedSubmission(ctx context.Context) (*model.QueuedSubmissionJob, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	var job *model.QueuedSubmissionJob
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var item model.QueuedSubmissionJob
		var contestID sql.NullInt64
		err := tx.QueryRowContext(ctx, `
			SELECT TOP 1
				s.submission_id,
				s.problem_id,
				s.contest_id,
				pl.language_name,
				s.source_code,
				p.time_limit_ms,
				p.memory_limit_mb
			FROM dbo.submissions s WITH (UPDLOCK, READPAST, ROWLOCK)
			INNER JOIN dbo.programming_languages pl ON pl.language_id = s.language_id
			INNER JOIN dbo.problems p ON p.problem_id = s.problem_id
			WHERE s.verdict IN ('QUEUE', 'PENDING')
			ORDER BY s.submitted_at ASC, s.submission_id ASC
		`).Scan(
			&item.SubmissionID,
			&item.ProblemID,
			&contestID,
			&item.Language,
			&item.SourceCode,
			&item.TimeLimitMS,
			&item.MemoryLimitMB,
		)
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		item.ContestID = nullInt64ToPtr(contestID)

		if _, err := tx.ExecContext(ctx, `
			UPDATE dbo.submissions
			SET verdict = 'JUDGING'
			WHERE submission_id = @p1
		`, item.SubmissionID); err != nil {
			return err
		}

		tcRows, err := tx.QueryContext(ctx, `
			SELECT test_case_id, input_data, expected_output, display_order
			FROM dbo.test_cases
			WHERE problem_id = @p1
			ORDER BY display_order ASC, test_case_id ASC
		`, item.ProblemID)
		if err != nil {
			return err
		}
		defer tcRows.Close()

		item.TestCases = make([]model.SubmissionTestCase, 0)
		for tcRows.Next() {
			var tc model.SubmissionTestCase
			if err := tcRows.Scan(&tc.TestCaseID, &tc.InputData, &tc.ExpectedOutput, &tc.DisplayOrder); err != nil {
				return err
			}
			item.TestCases = append(item.TestCases, tc)
		}
		if err := tcRows.Err(); err != nil {
			return err
		}

		job = &item
		return nil
	})
	if err != nil {
		return nil, err
	}
	return job, nil
}

// RequeueSubmission resets a submission back to QUEUE when a worker cannot execute it due to infrastructure failure.
func (r *SubmissionRepository) RequeueSubmission(ctx context.Context, submissionID int64) error {
	if r == nil || r.db == nil {
		return ErrNilDB
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE dbo.submissions
		SET verdict = 'QUEUE'
		WHERE submission_id = @p1 AND verdict = 'JUDGING'
	`, submissionID)
	return err
}

// SaveTestCaseResults persists per-test-case judge outcomes in dbo.submission_test_results.
func (r *SubmissionRepository) SaveTestCaseResults(
	ctx context.Context,
	submissionID int64,
	results []model.SubmissionTestResultInput,
) error {
	if r == nil || r.db == nil {
		return ErrNilDB
	}

	return WithTx(ctx, r.db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM dbo.submission_test_results
			WHERE submission_id = @p1
		`, submissionID); err != nil {
			return err
		}

		for _, res := range results {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO dbo.submission_test_results (
					submission_id, test_case_id, verdict, execution_time_ms, memory_used_kb, error_message
				)
				VALUES (@p1, @p2, @p3, @p4, @p5, @p6)
			`, submissionID, res.TestCaseID, res.Verdict, res.ExecutionTimeMS, res.MemoryUsedKB, res.ErrorMessage); err != nil {
				return err
			}
		}
		return nil
	})
}

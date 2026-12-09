package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

// ContestScoringMeta holds contest metadata loaded inside a standings transaction.
type ContestScoringMeta struct {
	ContestID       int64
	ContestCode     string
	ContestName     string
	ScoringType     string
	StartTime       time.Time
	DurationMinutes int
}

// ContestScoringProblem holds problem metadata for a contest.
type ContestScoringProblem struct {
	ProblemID    int64
	Label        string
	DisplayOrder int
	MaxScore     *int
}

// ContestScoringParticipant holds participant identity fields for standings ranking.
type ContestScoringParticipant struct {
	UserID      int64
	Username    string
	CountryCode *string
	Rating      int
}

// ContestScoringSubmission holds one submission row belonging to the contest.
type ContestScoringSubmission struct {
	SubmissionID    int64
	UserID          int64
	ProblemID       int64
	Verdict         string
	PassedTestCases int
	TotalTestCases  int
	SubmittedAt     time.Time
}

// ContestScoringSnapshot bundles all inputs needed to compute contest scores and standings.
type ContestScoringSnapshot struct {
	Contest      ContestScoringMeta
	Problems     []ContestScoringProblem
	Participants []ContestScoringParticipant
	Submissions  []ContestScoringSubmission
}

// ParticipantScoreUpdate carries recalculated aggregate scores and rank to persist.
type ParticipantScoreUpdate struct {
	UserID         int64
	ProblemsSolved int
	TotalScore     int
	Penalty        int
	FinalRank      int
}

// ResolveContestMeta resolves a contest ID, code, name, and scoring type.
func (r *ContestRepository) ResolveContestMeta(ctx context.Context, idOrCode string) (*ContestScoringMeta, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	clean := strings.TrimSpace(idOrCode)
	if clean == "" {
		return nil, ErrNotFound
	}

	var meta ContestScoringMeta
	err := r.db.QueryRowContext(ctx, `
		SELECT TOP 1 contest_id, contest_code, contest_name, scoring_type, start_time, duration_minutes
		FROM dbo.contests
		WHERE contest_code = @p1 OR contest_id = TRY_CAST(@p1 AS BIGINT)
	`, clean).Scan(
		&meta.ContestID, &meta.ContestCode, &meta.ContestName,
		&meta.ScoringType, &meta.StartTime, &meta.DurationMinutes,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &meta, nil
}

func (r *ContestRepository) loadContestSnapshot(ctx context.Context, q dbQuerier, contestID int64) (*ContestScoringSnapshot, error) {
	snap := &ContestScoringSnapshot{}
	err := q.QueryRowContext(ctx, `
		SELECT contest_id, contest_code, contest_name, scoring_type, start_time, duration_minutes
		FROM dbo.contests
		WHERE contest_id = @p1
	`, contestID).Scan(
		&snap.Contest.ContestID,
		&snap.Contest.ContestCode,
		&snap.Contest.ContestName,
		&snap.Contest.ScoringType,
		&snap.Contest.StartTime,
		&snap.Contest.DurationMinutes,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	pRows, err := q.QueryContext(ctx, `
		SELECT problem_id, problem_label, display_order, max_score
		FROM dbo.contest_problems
		WHERE contest_id = @p1
		ORDER BY display_order ASC
	`, contestID)
	if err != nil {
		return nil, err
	}
	defer pRows.Close()

	for pRows.Next() {
		var p ContestScoringProblem
		var maxScore sql.NullInt64
		if err := pRows.Scan(&p.ProblemID, &p.Label, &p.DisplayOrder, &maxScore); err != nil {
			return nil, err
		}
		p.MaxScore = nullIntPtr(maxScore)
		snap.Problems = append(snap.Problems, p)
	}
	if err := pRows.Err(); err != nil {
		return nil, err
	}

	uRows, err := q.QueryContext(ctx, `
		SELECT cp.user_id, u.username, up.country_code, u.rating
		FROM dbo.contest_participants cp
		INNER JOIN dbo.users u ON u.user_id = cp.user_id
		LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		WHERE cp.contest_id = @p1
	`, contestID)
	if err != nil {
		return nil, err
	}
	defer uRows.Close()

	for uRows.Next() {
		var u ContestScoringParticipant
		var cc sql.NullString
		if err := uRows.Scan(&u.UserID, &u.Username, &cc, &u.Rating); err != nil {
			return nil, err
		}
		u.CountryCode = nullStrToPtr(cc)
		snap.Participants = append(snap.Participants, u)
	}
	if err := uRows.Err(); err != nil {
		return nil, err
	}

	sRows, err := q.QueryContext(ctx, `
		SELECT submission_id, user_id, problem_id, verdict, passed_test_cases, total_test_cases, submitted_at
		FROM dbo.submissions
		WHERE contest_id = @p1
		ORDER BY submitted_at ASC, submission_id ASC
	`, contestID)
	if err != nil {
		return nil, err
	}
	defer sRows.Close()

	for sRows.Next() {
		var s ContestScoringSubmission
		if err := sRows.Scan(
			&s.SubmissionID, &s.UserID, &s.ProblemID, &s.Verdict,
			&s.PassedTestCases, &s.TotalTestCases, &s.SubmittedAt,
		); err != nil {
			return nil, err
		}
		snap.Submissions = append(snap.Submissions, s)
	}
	if err := sRows.Err(); err != nil {
		return nil, err
	}

	return snap, nil
}

// LoadContestSnapshot loads contest metadata, problems, participants, and submissions cleanly without modifying rows.
func (r *ContestRepository) LoadContestSnapshot(ctx context.Context, idOrCode string) (*ContestScoringSnapshot, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	meta, err := r.ResolveContestMeta(ctx, idOrCode)
	if err != nil {
		return nil, err
	}
	return r.loadContestSnapshot(ctx, r.db, meta.ContestID)
}

// RecalculateStandingsTx serializes contest scoring inside SQL Server using sp_getapplock,
// recomputes scores and ranks via computeFn, and persists them into dbo.contest_participants.
func (r *ContestRepository) RecalculateStandingsTx(
	ctx context.Context,
	contestID int64,
	computeFn func(*ContestScoringSnapshot) ([]model.ContestStandingRow, []ParticipantScoreUpdate),
) (*ContestScoringMeta, []model.ContestStandingRow, error) {
	if r == nil || r.db == nil {
		return nil, nil, ErrNilDB
	}

	var metaOut ContestScoringMeta
	var standingsOut []model.ContestStandingRow

	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		lockResource := fmt.Sprintf("contest_standings_%d", contestID)
		var lockRes int
		if err := tx.QueryRowContext(ctx, `
			DECLARE @res INT;
			EXEC @res = sp_getapplock
				@Resource = @p1,
				@LockMode = 'Exclusive',
				@LockOwner = 'Transaction',
				@LockTimeout = 10000;
			SELECT @res;
		`, lockResource).Scan(&lockRes); err != nil {
			return fmt.Errorf("acquire contest lock: %w", err)
		}
		if lockRes < 0 {
			return fmt.Errorf("failed to acquire contest scoring lock (code %d)", lockRes)
		}

		snap, err := r.loadContestSnapshot(ctx, tx, contestID)
		if err != nil {
			return err
		}

		standings, updates := computeFn(snap)
		for _, upd := range updates {
			if _, err := tx.ExecContext(ctx, `
				UPDATE dbo.contest_participants
				SET problems_solved = @p1,
				    total_score = @p2,
				    penalty = @p3,
				    final_rank = @p4
				WHERE contest_id = @p5 AND user_id = @p6
			`, upd.ProblemsSolved, upd.TotalScore, upd.Penalty, upd.FinalRank, contestID, upd.UserID); err != nil {
				return err
			}
		}

		metaOut = snap.Contest
		standingsOut = standings
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	return &metaOut, standingsOut, nil
}

package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	mssql "github.com/microsoft/go-mssqldb"
)

var (
	ErrAlreadyRegistered     = errors.New("user is already registered for this contest")
	ErrNotRegistered         = errors.New("user is not registered for this contest")
	ErrContestNotApproved    = errors.New("contest is not approved for registration")
	ErrContestEnded          = errors.New("contest has already ended")
	ErrContestCancelled      = errors.New("contest has been cancelled")
	ErrContestAlreadyStarted = errors.New("contest has already started")
	ErrContestNotStarted     = errors.New("contest has not started yet")
)

type ContestRepository struct {
	db *sql.DB
}

func NewContestRepository(db *sql.DB) *ContestRepository {
	return &ContestRepository{db: db}
}

func (r *ContestRepository) loadContestProblemCodesMap(ctx context.Context) (map[int64][]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT cp.contest_id, p.problem_code
		FROM dbo.contest_problems cp
		INNER JOIN dbo.problems p ON p.problem_id = cp.problem_id
		ORDER BY cp.contest_id, cp.display_order ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	m := make(map[int64][]string)
	for rows.Next() {
		var cid int64
		var code string
		if err := rows.Scan(&cid, &code); err != nil {
			return nil, err
		}
		m[cid] = append(m[cid], code)
	}
	return m, rows.Err()
}

func (r *ContestRepository) GetContests(ctx context.Context, username string, includeAll bool) ([]model.Contest, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	query := `
		SELECT
			c.contest_id,
			c.contest_code,
			c.contest_name,
			c.description,
			c.contest_type,
			c.start_time,
			c.end_time,
			c.duration_minutes,
			c.is_rated,
			c.scoring_type,
			c.review_status,
			c.status,
			u.username AS author,
			u.rating AS author_rating,
			c.created_at,
			ISNULL((SELECT COUNT(*) FROM dbo.contest_participants cp WHERE cp.contest_id = c.contest_id), 0) AS participant_count,
			CASE WHEN EXISTS (
				SELECT 1
				FROM dbo.contest_participants cp2
				INNER JOIN dbo.users u2 ON u2.user_id = cp2.user_id
				WHERE cp2.contest_id = c.contest_id AND u2.username = @p1
			) THEN CAST(1 AS BIT) ELSE CAST(0 AS BIT) END AS registered,
			(
				SELECT TOP 1 cp3.final_rank
				FROM dbo.contest_participants cp3
				INNER JOIN dbo.users u3 ON u3.user_id = cp3.user_id
				WHERE cp3.contest_id = c.contest_id AND u3.username = @p1
			) AS your_rank,
			(
				SELECT TOP 1 (urh.new_rating - urh.old_rating)
				FROM dbo.user_rating_history urh
				INNER JOIN dbo.users u4 ON u4.user_id = urh.user_id
				WHERE urh.contest_id = c.contest_id AND u4.username = @p1
			) AS rating_change
		FROM dbo.contests c
		INNER JOIN dbo.users u ON u.user_id = c.created_by
		WHERE (@p2 = 1 OR c.review_status = 'approved')
		ORDER BY c.start_time DESC;
	`

	incFlag := 0
	if includeAll {
		incFlag = 1
	}

	rows, err := r.db.QueryContext(ctx, query, strings.TrimSpace(username), incFlag)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	probMap, err := r.loadContestProblemCodesMap(ctx)
	if err != nil {
		return nil, err
	}

	contests := make([]model.Contest, 0)
	for rows.Next() {
		var c model.Contest
		var desc sql.NullString
		var startT, endT, createdT time.Time
		var yourRank, ratingChange sql.NullInt64

		if err := rows.Scan(
			&c.ContestID, &c.ContestCode, &c.ContestName, &desc, &c.ContestType,
			&startT, &endT, &c.DurationMinutes, &c.IsRated, &c.ScoringType,
			&c.ReviewStatus, &c.Status, &c.Author, &c.AuthorRating, &createdT,
			&c.ParticipantCount, &c.Registered, &yourRank, &ratingChange,
		); err != nil {
			return nil, err
		}

		c.Description = nullStrToPtr(desc)
		c.StartTime = formatTimeISO(startT)
		c.EndTime = formatTimeISO(endT)
		c.CreatedAt = formatTimeISO(createdT)
		c.YourRank = nullIntPtr(yourRank)
		c.RatingChange = nullIntPtr(ratingChange)
		if time.Now().UTC().Before(startT.UTC()) {
			c.Problems = []string{}
		} else {
			c.Problems = probMap[c.ContestID]
			if c.Problems == nil {
				c.Problems = []string{}
			}
		}
		contests = append(contests, c)
	}
	return contests, rows.Err()
}

func (r *ContestRepository) GetContestDetail(ctx context.Context, idOrCode, username string) (*model.ContestDetailResponse, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	cid, err := resolveContestID(ctx, r.db, idOrCode)
	if err != nil {
		return nil, err
	}

	all, err := r.GetContests(ctx, username, true)
	if err != nil {
		return nil, err
	}
	var target *model.Contest
	for i := range all {
		if all[i].ContestID == cid {
			target = &all[i]
			break
		}
	}
	if target == nil {
		return nil, sql.ErrNoRows
	}

	resp := &model.ContestDetailResponse{
		Contest:     *target,
		Problems:    []model.ContestProblemItem{},
		Standings:   []model.ContestStandingRow{},
		Submissions: []model.Submission{},
	}

	if startT, perr := time.Parse(time.RFC3339, target.StartTime); perr == nil && time.Now().UTC().Before(startT.UTC()) {
		resp.Contest.Problems = []string{}
		return resp, nil
	}

	// Problems in contest
	pRows, err := r.db.QueryContext(ctx, `
		SELECT
			p.problem_id,
			p.problem_code,
			cp.problem_label,
			p.title,
			cp.display_order,
			cp.max_score,
			p.time_limit_ms,
			p.memory_limit_mb,
			ISNULL((
				SELECT COUNT(DISTINCT s.user_id)
				FROM dbo.submissions s
				WHERE s.contest_id = cp.contest_id AND s.problem_id = p.problem_id AND s.verdict = 'AC'
			), 0) AS solved_count
		FROM dbo.contest_problems cp
		INNER JOIN dbo.problems p ON p.problem_id = cp.problem_id
		WHERE cp.contest_id = @p1
		ORDER BY cp.display_order ASC
	`, cid)
	if err != nil {
		return nil, err
	}
	defer pRows.Close()

	problemLabelByID := make(map[int64]string)
	for pRows.Next() {
		var item model.ContestProblemItem
		var maxScore sql.NullInt64
		if err := pRows.Scan(
			&item.ProblemID, &item.ProblemCode, &item.Label, &item.Title,
			&item.DisplayOrder, &maxScore, &item.TimeLimitMS, &item.MemoryLimitMB, &item.SolvedCount,
		); err != nil {
			return nil, err
		}
		item.MaxScore = nullIntPtr(maxScore)
		problemLabelByID[item.ProblemID] = item.Label
		resp.Problems = append(resp.Problems, item)
	}
	if err := pRows.Err(); err != nil {
		return nil, err
	}

	// Standings
	stRows, err := r.db.QueryContext(ctx, `
		SELECT
			CAST(ISNULL(cp.final_rank, ROW_NUMBER() OVER (ORDER BY cp.problems_solved DESC, cp.penalty ASC, cp.total_score DESC)) AS INT) AS rank,
			u.user_id,
			u.username,
			up.country_code,
			u.rating,
			cp.problems_solved,
			cp.penalty,
			cp.total_score
		FROM dbo.contest_participants cp
		INNER JOIN dbo.users u ON u.user_id = cp.user_id
		LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		WHERE cp.contest_id = @p1
		ORDER BY rank ASC, cp.problems_solved DESC, cp.penalty ASC
	`, cid)
	if err != nil {
		return nil, err
	}
	defer stRows.Close()

	standingIndexByUser := make(map[int64]int)
	for stRows.Next() {
		var row model.ContestStandingRow
		var cc sql.NullString
		if err := stRows.Scan(&row.Rank, &row.UserID, &row.Username, &cc, &row.Rating, &row.Solved, &row.Penalty, &row.TotalScore); err != nil {
			return nil, err
		}
		row.CountryCode = nullStrToPtr(cc)
		row.ProblemResults = make(map[string]model.ContestStandingProblemResult)
		standingIndexByUser[row.UserID] = len(resp.Standings)
		resp.Standings = append(resp.Standings, row)
	}
	if err := stRows.Err(); err != nil {
		return nil, err
	}

	// Contest submissions (also used to build per-problem standings cells)
	subRepo := NewSubmissionRepository(r.db)
	subs, err := subRepo.GetSubmissions(ctx, "", "", target.ContestCode)
	if err != nil {
		return nil, err
	}
	resp.Submissions = subs

	contestStart, _ := time.Parse(time.RFC3339, target.StartTime)
	// Iterate chronologically (oldest first) so attempts/AC time accumulate properly
	for i := len(subs) - 1; i >= 0; i-- {
		s := subs[i]
		idx, ok := standingIndexByUser[s.UserID]
		label, hasLabel := problemLabelByID[s.ProblemID]
		if !ok || !hasLabel {
			continue
		}
		cell := resp.Standings[idx].ProblemResults[label]
		if cell.Verdict == "AC" {
			continue
		}
		cell.Attempts++
		cell.Verdict = s.Verdict
		if s.Verdict == "AC" {
			subTime, err := time.Parse(time.RFC3339, s.SubmittedAt)
			if err == nil && !contestStart.IsZero() && subTime.After(contestStart) {
				mins := int(subTime.Sub(contestStart).Minutes())
				cell.Time = fmt.Sprintf("%d:%02d", mins/60, mins%60)
				cell.Penalty = mins + (cell.Attempts-1)*20
			}
		}
		resp.Standings[idx].ProblemResults[label] = cell
	}

	return resp, nil
}

func (r *ContestRepository) CreateContest(ctx context.Context, req model.CreateContestRequest) (*model.Contest, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	authorID, err := resolveUserID(ctx, tx, req.AuthorUsername)
	if err != nil {
		return nil, fmt.Errorf("author not found: %w", err)
	}

	code := strings.TrimSpace(req.ContestCode)
	if code == "" {
		code = fmt.Sprintf("DIV-%d", time.Now().Unix()%100000)
	}
	duration := req.DurationMinutes
	if duration <= 0 {
		duration = 120
	}

	startTime := time.Now().UTC().Add(72 * time.Hour)
	if strings.TrimSpace(req.StartTime) != "" {
		for _, layout := range []string{time.RFC3339, "2006-01-02 15:04", "2006-01-02T15:04"} {
			if parsed, perr := time.Parse(layout, strings.TrimSpace(req.StartTime)); perr == nil {
				startTime = parsed.UTC()
				break
			}
		}
	}
	endTime := startTime.Add(time.Duration(duration) * time.Minute)

	isRated := true
	if req.IsRated != nil {
		isRated = *req.IsRated
	}
	scoringType := strings.TrimSpace(req.ScoringType)
	if scoringType == "" {
		scoringType = "ICPC"
	}
	reviewStatus := strings.TrimSpace(req.ReviewStatus)
	if reviewStatus == "" {
		reviewStatus = "pending"
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "upcoming"
	}

	var contestID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO dbo.contests (
			contest_code, contest_name, description, contest_type, start_time, end_time,
			duration_minutes, is_rated, scoring_type, created_by, review_status, status
		)
		OUTPUT INSERTED.contest_id
		VALUES (@p1, @p2, NULLIF(@p3, ''), @p4, @p5, @p6, @p7, @p8, @p9, @p10, @p11, @p12)
	`,
		code, req.ContestName, req.Description, req.ContestType, startTime, endTime,
		duration, isRated, scoringType, authorID, reviewStatus, status,
	).Scan(&contestID)
	if err != nil {
		return nil, err
	}

	for idx, pCode := range req.Problems {
		pid, err := resolveProblemID(ctx, tx, pCode)
		if err != nil {
			continue
		}
		label := string(rune('A' + idx))
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO dbo.contest_problems (contest_id, problem_id, problem_label, display_order)
			VALUES (@p1, @p2, @p3, @p4)
		`, contestID, pid, label, idx+1); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	all, err := r.GetContests(ctx, req.AuthorUsername, true)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].ContestID == contestID {
			return &all[i], nil
		}
	}
	return nil, sql.ErrNoRows
}

func (r *ContestRepository) UpdateContestReviewStatus(ctx context.Context, idOrCode, reviewStatus string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE dbo.contests
		SET review_status = @p2
		WHERE contest_code = @p1 OR contest_id = TRY_CAST(@p1 AS BIGINT)
	`, idOrCode, reviewStatus)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

type ContestAccessInfo struct {
	ContestID     int64
	ReviewStatus  string
	Status        string
	IsParticipant bool
}

func (r *ContestRepository) GetContestAccessInfo(ctx context.Context, idOrCode string, userID int64) (*ContestAccessInfo, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	var info ContestAccessInfo
	err := r.db.QueryRowContext(ctx, `
		SELECT TOP 1
			c.contest_id,
			c.review_status,
			c.status,
			CASE WHEN EXISTS (
				SELECT 1
				FROM dbo.contest_participants cp
				WHERE cp.contest_id = c.contest_id AND cp.user_id = @p2
			) THEN CAST(1 AS BIT) ELSE CAST(0 AS BIT) END AS is_participant
		FROM dbo.contests c
		WHERE c.contest_code = @p1 OR c.contest_id = TRY_CAST(@p1 AS BIGINT)
	`, strings.TrimSpace(idOrCode), userID).Scan(
		&info.ContestID, &info.ReviewStatus, &info.Status, &info.IsParticipant,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func validateContestRegistration(reviewStatus, status string, endTime, now time.Time) error {
	if !strings.EqualFold(strings.TrimSpace(reviewStatus), "approved") {
		return ErrContestNotApproved
	}
	if strings.EqualFold(strings.TrimSpace(status), "cancelled") {
		return ErrContestCancelled
	}
	if strings.EqualFold(strings.TrimSpace(status), "past") || !now.UTC().Before(endTime.UTC()) {
		return ErrContestEnded
	}
	return nil
}

func validateContestUnregistration(status string, startTime, now time.Time) error {
	if !strings.EqualFold(strings.TrimSpace(status), "upcoming") || !now.UTC().Before(startTime.UTC()) {
		return ErrContestAlreadyStarted
	}
	return nil
}

func (r *ContestRepository) GetParticipants(ctx context.Context, idOrCode string) ([]model.ContestParticipant, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	cid, err := resolveContestID(ctx, r.db, strings.TrimSpace(idOrCode))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT cp.user_id, u.username, u.rating, cp.registered_at
		FROM dbo.contest_participants cp
		INNER JOIN dbo.users u ON u.user_id = cp.user_id
		WHERE cp.contest_id = @p1
		ORDER BY cp.registered_at ASC, cp.participant_id ASC
	`, cid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	participants := make([]model.ContestParticipant, 0)
	for rows.Next() {
		var p model.ContestParticipant
		var registeredAt time.Time
		if err := rows.Scan(&p.UserID, &p.Username, &p.Rating, &registeredAt); err != nil {
			return nil, err
		}
		p.RegisteredAt = formatTimeISO(registeredAt)
		participants = append(participants, p)
	}
	return participants, rows.Err()
}

func (r *ContestRepository) RegisterParticipant(ctx context.Context, idOrCode, username string) error {
	if r == nil || r.db == nil {
		return ErrNilDB
	}

	return WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var cid int64
		var startTime, endTime time.Time
		var reviewStatus, status string
		err := tx.QueryRowContext(ctx, `
			SELECT TOP 1 contest_id, start_time, end_time, review_status, status
			FROM dbo.contests WITH (UPDLOCK, HOLDLOCK)
			WHERE contest_code = @p1 OR contest_id = TRY_CAST(@p1 AS BIGINT)
		`, strings.TrimSpace(idOrCode)).Scan(&cid, &startTime, &endTime, &reviewStatus, &status)
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		if err != nil {
			return err
		}

		if err := validateContestRegistration(reviewStatus, status, endTime, time.Now().UTC()); err != nil {
			return err
		}

		uid, err := resolveUserID(ctx, tx, strings.TrimSpace(username))
		if err != nil {
			if err == sql.ErrNoRows {
				return ErrNotFound
			}
			return err
		}

		var exists int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM dbo.contest_participants WITH (UPDLOCK, HOLDLOCK)
			WHERE contest_id = @p1 AND user_id = @p2
		`, cid, uid).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			return ErrAlreadyRegistered
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO dbo.contest_participants (contest_id, user_id) VALUES (@p1, @p2)
		`, cid, uid); err != nil {
			var sqlErr mssql.Error
			if errors.As(err, &sqlErr) && (sqlErr.Number == 2627 || sqlErr.Number == 2601) {
				return ErrAlreadyRegistered
			}
			return err
		}

		return nil
	})
}

func (r *ContestRepository) UnregisterParticipant(ctx context.Context, idOrCode, username string) error {
	if r == nil || r.db == nil {
		return ErrNilDB
	}

	return WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var cid int64
		var startTime time.Time
		var status string
		err := tx.QueryRowContext(ctx, `
			SELECT TOP 1 contest_id, start_time, status
			FROM dbo.contests WITH (UPDLOCK, HOLDLOCK)
			WHERE contest_code = @p1 OR contest_id = TRY_CAST(@p1 AS BIGINT)
		`, strings.TrimSpace(idOrCode)).Scan(&cid, &startTime, &status)
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		if err != nil {
			return err
		}

		if err := validateContestUnregistration(status, startTime, time.Now().UTC()); err != nil {
			return err
		}

		uid, err := resolveUserID(ctx, tx, strings.TrimSpace(username))
		if err != nil {
			if err == sql.ErrNoRows {
				return ErrNotFound
			}
			return err
		}

		res, err := tx.ExecContext(ctx, `
			DELETE FROM dbo.contest_participants
			WHERE contest_id = @p1 AND user_id = @p2
		`, cid, uid)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotRegistered
		}
		return nil
	})
}

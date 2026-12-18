package repository

import (
	"context"
	"database/sql"
	"math"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

// GetUserStats aggregates submission counts, verdict stats, solved problem counts,
// language usage, tag/rating distributions, and daily activity from platform tables.
func (r *UserRepository) GetUserStats(ctx context.Context, username string) (*model.UserStatsResponse, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	clean := strings.TrimSpace(username)
	if clean == "" {
		return nil, ErrNotFound
	}

	var stats model.UserStatsResponse
	err := r.db.QueryRowContext(ctx, `
		WITH ranked AS (
			SELECT
				user_id,
				username,
				rating,
				max_rating,
				CAST(DENSE_RANK() OVER (ORDER BY rating DESC) AS INT) AS global_rank
			FROM dbo.users
		)
		SELECT user_id, username, rating, max_rating, global_rank
		FROM ranked
		WHERE username = @p1
	`, clean).Scan(
		&stats.UserID, &stats.Username, &stats.Rating, &stats.MaxRating, &stats.GlobalRank,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	stats.RankTitle = RatingRankTitle(stats.Rating)
	stats.VerdictStats = []model.VerdictStat{}
	stats.LanguageStats = []model.LanguageStat{}
	stats.SolvedByRating = []model.RatingDistributionBucket{}
	stats.SolvedByTag = []model.TagStat{}
	stats.DailyActivity = []model.DailyActivityItem{}

	// Verdict breakdown and submission totals
	vRows, err := r.db.QueryContext(ctx, `
		SELECT verdict, COUNT(*) AS cnt
		FROM dbo.submissions
		WHERE user_id = @p1
		GROUP BY verdict
		ORDER BY cnt DESC, verdict ASC
	`, stats.UserID)
	if err != nil {
		return nil, err
	}
	defer vRows.Close()

	type rawVerdict struct {
		verdict string
		count   int
	}
	var rawVerdicts []rawVerdict
	for vRows.Next() {
		var rv rawVerdict
		if err := vRows.Scan(&rv.verdict, &rv.count); err != nil {
			return nil, err
		}
		stats.TotalSubmissions += rv.count
		if strings.EqualFold(rv.verdict, "AC") {
			stats.AcceptedSubmissions += rv.count
		}
		rawVerdicts = append(rawVerdicts, rv)
	}
	if err := vRows.Err(); err != nil {
		return nil, err
	}
	for _, rv := range rawVerdicts {
		pct := 0.0
		if stats.TotalSubmissions > 0 {
			pct = math.Round((float64(rv.count)/float64(stats.TotalSubmissions))*10000) / 100
		}
		stats.VerdictStats = append(stats.VerdictStats, model.VerdictStat{
			Verdict:    rv.verdict,
			Count:      rv.count,
			Percentage: pct,
		})
	}
	if stats.TotalSubmissions > 0 {
		stats.AcceptanceRate = math.Round((float64(stats.AcceptedSubmissions)/float64(stats.TotalSubmissions))*10000) / 100
	}

	// Language stats
	lRows, err := r.db.QueryContext(ctx, `
		SELECT pl.language_name, COUNT(*) AS cnt
		FROM dbo.submissions s
		INNER JOIN dbo.programming_languages pl ON pl.language_id = s.language_id
		WHERE s.user_id = @p1
		GROUP BY pl.language_name
		ORDER BY cnt DESC, pl.language_name ASC
	`, stats.UserID)
	if err != nil {
		return nil, err
	}
	defer lRows.Close()
	for lRows.Next() {
		var ls model.LanguageStat
		if err := lRows.Scan(&ls.Language, &ls.Count); err != nil {
			return nil, err
		}
		stats.LanguageStats = append(stats.LanguageStats, ls)
	}
	if err := lRows.Err(); err != nil {
		return nil, err
	}

	// Solved and attempted problems
	if err := r.db.QueryRowContext(ctx, `
		SELECT
			ISNULL(SUM(CASE WHEN is_solved = 1 THEN 1 ELSE 0 END), 0),
			COUNT(*)
		FROM dbo.user_problem_progress
		WHERE user_id = @p1
	`, stats.UserID).Scan(&stats.ProblemsSolved, &stats.ProblemsAttempted); err != nil {
		return nil, err
	}

	// Contests participated
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM dbo.contest_participants WHERE user_id = @p1
	`, stats.UserID).Scan(&stats.ContestsParticipated); err != nil {
		return nil, err
	}

	// Solved by rating
	distRows, err := r.db.QueryContext(ctx, `
		SELECT ISNULL(p.difficulty_rating, 800) AS rating, COUNT(*) AS cnt
		FROM dbo.user_problem_progress upp
		INNER JOIN dbo.problems p ON p.problem_id = upp.problem_id
		WHERE upp.user_id = @p1 AND upp.is_solved = 1
		GROUP BY ISNULL(p.difficulty_rating, 800)
		ORDER BY rating ASC
	`, stats.UserID)
	if err != nil {
		return nil, err
	}
	defer distRows.Close()
	for distRows.Next() {
		var b model.RatingDistributionBucket
		if err := distRows.Scan(&b.Rating, &b.Count); err != nil {
			return nil, err
		}
		stats.SolvedByRating = append(stats.SolvedByRating, b)
	}
	if err := distRows.Err(); err != nil {
		return nil, err
	}

	// Solved by tag
	tagRows, err := r.db.QueryContext(ctx, `
		SELECT t.tag_name, COUNT(*) AS cnt
		FROM dbo.user_problem_progress upp
		INNER JOIN dbo.problem_tags pt ON pt.problem_id = upp.problem_id
		INNER JOIN dbo.tags t ON t.tag_id = pt.tag_id
		WHERE upp.user_id = @p1 AND upp.is_solved = 1
		GROUP BY t.tag_name
		ORDER BY cnt DESC, t.tag_name ASC
	`, stats.UserID)
	if err != nil {
		return nil, err
	}
	defer tagRows.Close()
	for tagRows.Next() {
		var ts model.TagStat
		if err := tagRows.Scan(&ts.Tag, &ts.SolvedCount); err != nil {
			return nil, err
		}
		stats.SolvedByTag = append(stats.SolvedByTag, ts)
	}
	if err := tagRows.Err(); err != nil {
		return nil, err
	}

	// Daily activity (last 365 days)
	actRows, err := r.db.QueryContext(ctx, `
		SELECT activity_date, submission_count, accepted_count, problems_solved
		FROM dbo.user_daily_activity
		WHERE user_id = @p1
		  AND activity_date >= DATEADD(DAY, -365, CAST(SYSUTCDATETIME() AS DATE))
		ORDER BY activity_date ASC
	`, stats.UserID)
	if err != nil {
		return nil, err
	}
	defer actRows.Close()
	for actRows.Next() {
		var item model.DailyActivityItem
		var dt time.Time
		if err := actRows.Scan(&dt, &item.SubmissionCount, &item.AcceptedCount, &item.ProblemsSolved); err != nil {
			return nil, err
		}
		item.Date = dt.Format("2006-01-02")
		stats.DailyActivity = append(stats.DailyActivity, item)
	}
	if err := actRows.Err(); err != nil {
		return nil, err
	}

	return &stats, nil
}

// GetUserActivity returns daily activity history and recent submissions for a user.
func (r *UserRepository) GetUserActivity(ctx context.Context, username string, days int) (*model.UserActivityResponse, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	clean := strings.TrimSpace(username)
	if clean == "" {
		return nil, ErrNotFound
	}
	if days <= 0 {
		days = 365
	}

	var resp model.UserActivityResponse
	err := r.db.QueryRowContext(ctx, `
		SELECT user_id, username FROM dbo.users WHERE username = @p1
	`, clean).Scan(&resp.UserID, &resp.Username)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	resp.Days = days
	resp.DailyActivity = []model.DailyActivityItem{}
	resp.RecentSubmissions = []model.Submission{}

	actRows, err := r.db.QueryContext(ctx, `
		SELECT activity_date, submission_count, accepted_count, problems_solved
		FROM dbo.user_daily_activity
		WHERE user_id = @p1
		  AND activity_date >= DATEADD(DAY, -@p2, CAST(SYSUTCDATETIME() AS DATE))
		ORDER BY activity_date ASC
	`, resp.UserID, days)
	if err != nil {
		return nil, err
	}
	defer actRows.Close()
	for actRows.Next() {
		var item model.DailyActivityItem
		var dt time.Time
		if err := actRows.Scan(&dt, &item.SubmissionCount, &item.AcceptedCount, &item.ProblemsSolved); err != nil {
			return nil, err
		}
		item.Date = dt.Format("2006-01-02")
		resp.TotalSubmissions += item.SubmissionCount
		resp.AcceptedSubmissions += item.AcceptedCount
		resp.ProblemsSolved += item.ProblemsSolved
		resp.DailyActivity = append(resp.DailyActivity, item)
	}
	if err := actRows.Err(); err != nil {
		return nil, err
	}

	subRepo := NewSubmissionRepository(r.db)
	subs, err := subRepo.GetSubmissions(ctx, resp.Username, "", "")
	if err != nil {
		return nil, err
	}
	if len(subs) > 20 {
		subs = subs[:20]
	}
	resp.RecentSubmissions = subs

	return &resp, nil
}

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

// RatingRankTitle maps a competitive rating to its Codeforces-style rank tier title.
func RatingRankTitle(rating int) string {
	switch {
	case rating <= 0:
		return "Unrated"
	case rating >= 3000:
		return "Legendary Grandmaster"
	case rating >= 2600:
		return "International Grandmaster"
	case rating >= 2400:
		return "Grandmaster"
	case rating >= 2300:
		return "International Master"
	case rating >= 2100:
		return "Master"
	case rating >= 1900:
		return "Candidate Master"
	case rating >= 1600:
		return "Expert"
	case rating >= 1400:
		return "Specialist"
	case rating >= 1200:
		return "Pupil"
	default:
		return "Newbie"
	}
}

func rankTierBounds(tier string) (minRating *int, maxRating *int, err error) {
	intPtr := func(v int) *int { return &v }
	normalized := strings.ToLower(strings.TrimSpace(tier))
	normalized = strings.ReplaceAll(normalized, "_", " ")
	normalized = strings.ReplaceAll(normalized, "-", " ")

	switch normalized {
	case "", "all":
		return nil, nil, nil
	case "newbie":
		return nil, intPtr(1199), nil
	case "pupil":
		return intPtr(1200), intPtr(1399), nil
	case "specialist":
		return intPtr(1400), intPtr(1599), nil
	case "expert":
		return intPtr(1600), intPtr(1899), nil
	case "candidate master", "cm":
		return intPtr(1900), intPtr(2099), nil
	case "master":
		return intPtr(2100), intPtr(2299), nil
	case "international master", "im":
		return intPtr(2300), intPtr(2399), nil
	case "grandmaster", "gm":
		return intPtr(2400), intPtr(2599), nil
	case "international grandmaster", "igm":
		return intPtr(2600), intPtr(2999), nil
	case "legendary grandmaster", "lgm":
		return intPtr(3000), nil, nil
	default:
		return nil, nil, fmt.Errorf("invalid rank_tier filter: %q", tier)
	}
}

func buildLeaderboardQuery(params model.LeaderboardQueryParams) (selectSQL string, countSQL string, args []any, err error) {
	page := params.Page
	if page <= 0 {
		page = 1
	}
	limit := params.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	args = make([]any, 0, 8)
	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("@p%d", len(args))
	}

	activePredicate := "WHERE u.is_active = 1"
	if params.IncludeInactive {
		activePredicate = ""
	}

	var where []string

	if q := strings.TrimSpace(params.Search); q != "" {
		likeRef := addArg("%" + escapeSQLLike(q) + "%")
		where = append(where, fmt.Sprintf(
			"(ru.username LIKE %s ESCAPE '\\' OR ru.display_name LIKE %s ESCAPE '\\' OR ru.university LIKE %s ESCAPE '\\')",
			likeRef, likeRef, likeRef,
		))
	}

	if country := strings.TrimSpace(params.Country); country != "" && !strings.EqualFold(country, "all") {
		cRef := addArg(country)
		where = append(where, "UPPER(ru.country_code) = UPPER("+cRef+")")
	}

	if params.MinRating != nil {
		minRef := addArg(*params.MinRating)
		where = append(where, "ru.rating >= "+minRef)
	}
	if params.MaxRating != nil {
		maxRef := addArg(*params.MaxRating)
		where = append(where, "ru.rating <= "+maxRef)
	}

	tierMin, tierMax, err := rankTierBounds(params.RankTier)
	if err != nil {
		return "", "", nil, err
	}
	if tierMin != nil {
		minRef := addArg(*tierMin)
		where = append(where, "ru.rating >= "+minRef)
	}
	if tierMax != nil {
		maxRef := addArg(*tierMax)
		where = append(where, "ru.rating <= "+maxRef)
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "\n\t\tWHERE " + strings.Join(where, " AND ")
	}

	sortKey := strings.ToLower(strings.TrimSpace(params.Sort))
	orderDir := strings.ToLower(strings.TrimSpace(params.Order))

	var sortExpr, defaultDir string
	switch sortKey {
	case "", "rating", "rank":
		sortExpr = "ru.rating"
		defaultDir = "DESC"
	case "max_rating":
		sortExpr = "ru.max_rating"
		defaultDir = "DESC"
	case "rating_change", "change":
		sortExpr = "ISNULL(ru.last_rating_change, 0)"
		defaultDir = "DESC"
	case "problems_solved", "solved":
		sortExpr = "ru.problems_solved"
		defaultDir = "DESC"
	case "contests", "contests_participated":
		sortExpr = "ru.contests_participated"
		defaultDir = "DESC"
	case "contribution":
		sortExpr = "ru.contribution_score"
		defaultDir = "DESC"
	case "username":
		sortExpr = "ru.username"
		defaultDir = "ASC"
	default:
		return "", "", nil, fmt.Errorf("invalid sort field: %q", params.Sort)
	}

	switch orderDir {
	case "":
		orderDir = defaultDir
	case "asc":
		orderDir = "ASC"
	case "desc":
		orderDir = "DESC"
	default:
		return "", "", nil, fmt.Errorf("invalid sort order: %q", params.Order)
	}

	cte := fmt.Sprintf(`
		WITH ranked_users AS (
			SELECT u.user_id,
			       u.username,
			       up.display_name,
			       r.role_name AS role,
			       u.is_active,
			       u.rating,
			       u.max_rating,
			       u.contribution_score,
			       up.avatar_url,
			       up.country_code,
			       up.university,
			       DENSE_RANK() OVER (ORDER BY u.rating DESC) AS global_rank,
			       ISNULL(ps.problems_solved, 0) AS problems_solved,
			       ISNULL(cp.contests_participated, 0) AS contests_participated,
			       latest_rh.rating_change AS last_rating_change,
			       latest_rh.rated_at AS last_rated_at
			FROM dbo.users u
			INNER JOIN dbo.roles r ON r.role_id = u.role_id
			LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
			LEFT JOIN (
				SELECT user_id, COUNT(*) AS problems_solved
				FROM dbo.user_problem_progress
				WHERE is_solved = 1
				GROUP BY user_id
			) ps ON ps.user_id = u.user_id
			LEFT JOIN (
				SELECT user_id, COUNT(*) AS contests_participated
				FROM dbo.contest_participants
				GROUP BY user_id
			) cp ON cp.user_id = u.user_id
			OUTER APPLY (
				SELECT TOP 1
				       (urh.new_rating - urh.old_rating) AS rating_change,
				       urh.rated_at
				FROM dbo.user_rating_history urh
				WHERE urh.user_id = u.user_id
				ORDER BY urh.rated_at DESC, urh.history_id DESC
			) latest_rh
			%s
		)`, activePredicate)

	countSQL = cte + "\n\t\tSELECT COUNT(*)\n\t\tFROM ranked_users ru" + whereClause

	offset := (page - 1) * limit
	offsetRef := addArg(offset)
	limitRef := addArg(limit)

	selectSQL = fmt.Sprintf(`%s
		SELECT ru.user_id, ru.username, ru.display_name, ru.role, ru.is_active,
		       ru.rating, ru.max_rating, ru.last_rating_change, ru.last_rated_at,
		       ru.contribution_score, ru.avatar_url, ru.country_code, ru.university,
		       ru.global_rank, ru.problems_solved, ru.contests_participated,
		       COUNT(*) OVER() AS total_count
		FROM ranked_users ru%s
		ORDER BY %s %s, ru.max_rating DESC, ru.user_id ASC
		OFFSET %s ROWS FETCH NEXT %s ROWS ONLY
	`, cte, whereClause, sortExpr, orderDir, offsetRef, limitRef)

	return selectSQL, countSQL, args, nil
}

// GetLeaderboard returns paginated global rankings and latest rating changes from SQL Server.
func (r *UserRepository) GetLeaderboard(ctx context.Context, params model.LeaderboardQueryParams) (*model.PaginatedLeaderboardResponse, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	page := params.Page
	if page <= 0 {
		page = 1
	}
	limit := params.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	selectSQL, countSQL, args, err := buildLeaderboardQuery(params)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, selectSQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.LeaderboardUser, 0, limit)
	totalCount := 0

	for rows.Next() {
		var item model.LeaderboardUser
		var displayName, avatarURL, countryCode, university sql.NullString
		var lastRatingChange sql.NullInt64
		var lastRatedAt sql.NullTime

		if err := rows.Scan(
			&item.UserID, &item.Username, &displayName, &item.Role, &item.IsActive,
			&item.Rating, &item.MaxRating, &lastRatingChange, &lastRatedAt,
			&item.ContributionScore, &avatarURL, &countryCode, &university,
			&item.GlobalRank, &item.ProblemsSolved, &item.ContestsParticipated,
			&totalCount,
		); err != nil {
			return nil, err
		}

		item.DisplayName = nullStrToPtr(displayName)
		item.AvatarURL = nullStrToPtr(avatarURL)
		item.CountryCode = nullStrToPtr(countryCode)
		item.University = nullStrToPtr(university)
		item.LastRatingChange = nullIntPtr(lastRatingChange)
		item.LastRatedAt = nullTimeToPtr(lastRatedAt)
		item.RankTitle = RatingRankTitle(item.Rating)

		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(items) == 0 && page > 1 {
		countArgs := args[:len(args)-2]
		if err := r.db.QueryRowContext(ctx, countSQL, countArgs...).Scan(&totalCount); err != nil {
			return nil, err
		}
	}

	totalPages := 0
	if totalCount > 0 {
		totalPages = (totalCount + limit - 1) / limit
	}

	return &model.PaginatedLeaderboardResponse{
		Items: items,
		Pagination: model.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      totalCount,
			TotalPages: totalPages,
		},
	}, nil
}

// GetUserRatingHistory returns a user's ranking summary and chronological contest rating changes.
func (r *UserRepository) GetUserRatingHistory(ctx context.Context, username string) (*model.UserRatingInfoResponse, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	cleanUser := strings.TrimSpace(username)
	if cleanUser == "" {
		return nil, ErrNotFound
	}

	var resp model.UserRatingInfoResponse
	var displayName, countryCode sql.NullString
	var lastRatingChange sql.NullInt64

	err := r.db.QueryRowContext(ctx, `
		WITH ranked AS (
			SELECT u.user_id,
			       u.username,
			       up.display_name,
			       up.country_code,
			       u.rating,
			       u.max_rating,
			       DENSE_RANK() OVER (ORDER BY u.rating DESC) AS global_rank
			FROM dbo.users u
			LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
			WHERE u.is_active = 1
		)
		SELECT r.user_id, r.username, r.display_name, r.country_code,
		       r.rating, r.max_rating, r.global_rank,
		       (SELECT COUNT(*) FROM dbo.contest_participants cp WHERE cp.user_id = r.user_id) AS contests_participated,
		       latest_rh.rating_change
		FROM ranked r
		OUTER APPLY (
			SELECT TOP 1 (urh.new_rating - urh.old_rating) AS rating_change
			FROM dbo.user_rating_history urh
			WHERE urh.user_id = r.user_id
			ORDER BY urh.rated_at DESC, urh.history_id DESC
		) latest_rh
		WHERE LOWER(r.username) = LOWER(@p1)
	`, cleanUser).Scan(
		&resp.UserID, &resp.Username, &displayName, &countryCode,
		&resp.Rating, &resp.MaxRating, &resp.GlobalRank,
		&resp.ContestsParticipated, &lastRatingChange,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	resp.DisplayName = nullStrToPtr(displayName)
	resp.CountryCode = nullStrToPtr(countryCode)
	resp.LastRatingChange = nullIntPtr(lastRatingChange)
	resp.RankTitle = RatingRankTitle(resp.Rating)
	resp.MaxRankTitle = RatingRankTitle(resp.MaxRating)
	resp.RatingHistory = make([]model.RatingHistoryItem, 0)

	rows, err := r.db.QueryContext(ctx, `
		SELECT urh.contest_id, c.contest_code, c.contest_name, urh.rated_at,
		       urh.old_rating, urh.new_rating, urh.rank
		FROM dbo.user_rating_history urh
		INNER JOIN dbo.contests c ON c.contest_id = urh.contest_id
		WHERE urh.user_id = @p1
		ORDER BY urh.rated_at ASC, urh.history_id ASC
	`, resp.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item model.RatingHistoryItem
		var ratedAt sql.NullTime
		if err := rows.Scan(
			&item.ContestID, &item.ContestCode, &item.ContestName, &ratedAt,
			&item.OldRating, &item.NewRating, &item.Rank,
		); err != nil {
			return nil, err
		}
		if ratedAt.Valid {
			item.Date = ratedAt.Time.UTC().Format("2006-01-02")
		}
		item.Change = item.NewRating - item.OldRating
		resp.RatingHistory = append(resp.RatingHistory, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &resp, nil
}

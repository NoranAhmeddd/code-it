package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

// TagSummary represents a problem tag along with how many approved problems use it.
type TagSummary struct {
	TagID        int    `json:"tag_id"`
	TagName      string `json:"tag_name"`
	ProblemCount int    `json:"problem_count"`
}

func escapeSQLLike(input string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`, `[`, `\[`)
	return r.Replace(input)
}

func buildProblemsQuery(params model.ProblemQueryParams) (selectSQL string, countSQL string, args []any, err error) {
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

	var joins strings.Builder
	var where []string
	args = make([]any, 0, 8)
	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("@p%d", len(args))
	}

	// Status filter (defaults to approved arena problems unless explicitly overridden).
	status := strings.ToLower(strings.TrimSpace(params.Status))
	switch status {
	case "":
		where = append(where, "p.status = 'approved'")
	case "all":
		// No status restriction.
	case "draft", "pending", "approved", "rejected", "archived":
		pRef := addArg(status)
		where = append(where, "p.status = "+pRef)
	default:
		return "", "", nil, fmt.Errorf("invalid status filter: %q", params.Status)
	}

	// Search by problem code, slug, title, or statement.
	if q := strings.TrimSpace(params.Search); q != "" {
		likeRef := addArg("%" + escapeSQLLike(q) + "%")
		where = append(where, fmt.Sprintf(
			"(p.problem_code LIKE %s ESCAPE '\\' OR p.slug LIKE %s ESCAPE '\\' OR p.title LIKE %s ESCAPE '\\' OR p.statement LIKE %s ESCAPE '\\')",
			likeRef, likeRef, likeRef, likeRef,
		))
	}

	// Difficulty bucket or numeric rating filter.
	if diff := strings.ToLower(strings.TrimSpace(params.Difficulty)); diff != "" && diff != "all" {
		switch diff {
		case "easy":
			where = append(where, "p.difficulty_rating IS NOT NULL AND p.difficulty_rating < 1400")
		case "medium":
			where = append(where, "p.difficulty_rating >= 1400 AND p.difficulty_rating < 2000")
		case "hard":
			where = append(where, "p.difficulty_rating >= 2000")
		default:
			return "", "", nil, fmt.Errorf("invalid difficulty filter: %q", params.Difficulty)
		}
	}

	if params.MinRating != nil {
		minRef := addArg(*params.MinRating)
		where = append(where, "p.difficulty_rating >= "+minRef)
	}
	if params.MaxRating != nil {
		maxRef := addArg(*params.MaxRating)
		where = append(where, "p.difficulty_rating <= "+maxRef)
	}

	if div := strings.TrimSpace(params.Division); div != "" && strings.ToLower(div) != "all" {
		divRef := addArg(div)
		where = append(where, "LOWER(p.target_division) = LOWER("+divRef+")")
	}

	// Tag filters (must match all specified non-empty tags).
	seenTags := make(map[string]struct{})
	for _, rawTag := range params.Tags {
		cleanTag := strings.TrimSpace(rawTag)
		if cleanTag == "" || strings.EqualFold(cleanTag, "all") {
			continue
		}
		lowerTag := strings.ToLower(cleanTag)
		if _, dup := seenTags[lowerTag]; dup {
			continue
		}
		seenTags[lowerTag] = struct{}{}
		tagRef := addArg(cleanTag)
		where = append(where, fmt.Sprintf(
			"EXISTS (SELECT 1 FROM dbo.problem_tags pt INNER JOIN dbo.tags t ON t.tag_id = pt.tag_id WHERE pt.problem_id = p.problem_id AND LOWER(t.tag_name) = LOWER(%s))",
			tagRef,
		))
	}

	// Per-user problem progress join and filter.
	userStatusExpr := "CAST(NULL AS VARCHAR(20))"
	viewerUsername := strings.TrimSpace(params.Username)
	if viewerUsername != "" {
		userRef := addArg(viewerUsername)
		joins.WriteString("\n\t\tLEFT JOIN dbo.users viewer ON LOWER(viewer.username) = LOWER(" + userRef + ")")
		joins.WriteString("\n\t\tLEFT JOIN dbo.user_problem_progress upp ON upp.problem_id = p.problem_id AND upp.user_id = viewer.user_id")
		userStatusExpr = "CASE WHEN viewer.user_id IS NULL THEN NULL WHEN upp.is_solved = 1 THEN 'solved' WHEN upp.attempt_count > 0 THEN 'attempted' ELSE 'unattempted' END"
	}

	userStatusFilter := strings.ToLower(strings.TrimSpace(params.UserStatus))
	if userStatusFilter != "" && userStatusFilter != "all" {
		if viewerUsername == "" {
			return "", "", nil, fmt.Errorf("user parameter is required when filtering by user_status")
		}
		switch userStatusFilter {
		case "solved":
			where = append(where, "upp.is_solved = 1")
		case "attempted":
			where = append(where, "upp.problem_id IS NOT NULL AND upp.is_solved = 0 AND upp.attempt_count > 0")
		case "unattempted":
			where = append(where, "(upp.problem_id IS NULL OR (upp.is_solved = 0 AND upp.attempt_count = 0))")
		case "unsolved":
			where = append(where, "(upp.problem_id IS NULL OR upp.is_solved = 0)")
		default:
			return "", "", nil, fmt.Errorf("invalid user_status filter: %q", params.UserStatus)
		}
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "\n\t\tWHERE " + strings.Join(where, " AND ")
	}

	// Allowlisted ORDER BY column + direction.
	sortKey := strings.ToLower(strings.TrimSpace(params.Sort))
	orderDir := strings.ToLower(strings.TrimSpace(params.Order))

	var sortExpr, defaultDir string
	switch sortKey {
	case "", "code", "id", "problem_code":
		sortExpr = "p.problem_code"
		defaultDir = "ASC"
	case "rating", "difficulty":
		sortExpr = "ISNULL(p.difficulty_rating, 999999)"
		defaultDir = "ASC"
	case "title":
		sortExpr = "p.title"
		defaultDir = "ASC"
	case "accepted", "solved":
		sortExpr = "ISNULL(sc.accepted_count, 0)"
		defaultDir = "DESC"
	case "submissions":
		sortExpr = "ISNULL(sc.submissions_count, 0)"
		defaultDir = "DESC"
	case "acceptance":
		sortExpr = "CASE WHEN ISNULL(sc.submissions_count, 0) = 0 THEN 0.0 ELSE CAST(ISNULL(sc.accepted_count, 0) AS FLOAT) / sc.submissions_count END"
		defaultDir = "DESC"
	case "newest", "created_at":
		sortExpr = "p.created_at"
		defaultDir = "DESC"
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

	fromAndJoins := `
		FROM dbo.problems p
		INNER JOIN dbo.users u ON u.user_id = p.created_by
		LEFT JOIN (
			SELECT s.problem_id,
			       COUNT(*) AS submissions_count,
			       SUM(CASE WHEN s.verdict = 'AC' THEN 1 ELSE 0 END) AS accepted_count
			FROM dbo.submissions s
			GROUP BY s.problem_id
		) sc ON sc.problem_id = p.problem_id` + joins.String()

	countSQL = "SELECT COUNT(*)" + fromAndJoins + whereClause

	offset := (page - 1) * limit
	offsetRef := addArg(offset)
	limitRef := addArg(limit)

	selectSQL = fmt.Sprintf(`
		SELECT p.problem_id, p.problem_code, p.slug, p.title, p.statement,
		       p.input_format, p.output_format, p.constraints,
		       p.difficulty_rating, p.target_division, p.time_limit_ms, p.memory_limit_mb,
		       p.status, u.username AS author, u.rating AS author_rating, p.created_at,
		       ISNULL(sc.submissions_count, 0) AS submissions_count,
		       ISNULL(sc.accepted_count, 0) AS accepted_count,
		       %s AS user_status,
		       COUNT(*) OVER() AS total_count
		%s%s
		ORDER BY %s %s, p.problem_id ASC
		OFFSET %s ROWS FETCH NEXT %s ROWS ONLY
	`, userStatusExpr, fromAndJoins, whereClause, sortExpr, orderDir, offsetRef, limitRef)

	return selectSQL, countSQL, args, nil
}

// GetProblems returns paginated, filtered, and sorted problems from SQL Server.
func (r *ProblemRepository) GetProblems(ctx context.Context, params model.ProblemQueryParams) (*model.PaginatedProblemsResponse, error) {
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

	selectSQL, countSQL, args, err := buildProblemsQuery(params)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, selectSQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.Problem, 0, limit)
	problemIDs := make([]int64, 0, limit)
	totalCount := 0

	for rows.Next() {
		var p model.Problem
		var code, slug, title, stmt, inFmt, outFmt, constr, div, st, author, userStatus sql.NullString
		var diff, tl, ml, authorRating sql.NullInt64
		var createdAt sql.NullTime

		if err := rows.Scan(
			&p.ProblemID, &code, &slug, &title, &stmt,
			&inFmt, &outFmt, &constr,
			&diff, &div, &tl, &ml,
			&st, &author, &authorRating, &createdAt,
			&p.SubmissionsCount, &p.AcceptedCount,
			&userStatus,
			&totalCount,
		); err != nil {
			return nil, err
		}

		p.ProblemCode = nullStrToPtr(code)
		p.Slug = nullStrToPtr(slug)
		p.Title = nullStrToPtr(title)
		p.Statement = nullStrToPtr(stmt)
		p.InputFormat = nullStrToPtr(inFmt)
		p.OutputFormat = nullStrToPtr(outFmt)
		p.Constraints = nullStrToPtr(constr)
		p.DifficultyRating = nullInt64ToPtr(diff)
		p.TargetDivision = nullStrToPtr(div)
		p.TimeLimitMS = nullInt64ToPtr(tl)
		p.MemoryLimitMB = nullInt64ToPtr(ml)
		p.Status = nullStrToPtr(st)
		p.Author = nullStrToPtr(author)
		p.AuthorRating = nullIntPtr(authorRating)
		p.CreatedAt = nullTimeToPtr(createdAt)
		p.UserStatus = nullStrToPtr(userStatus)
		p.Tags = []string{}

		items = append(items, p)
		problemIDs = append(problemIDs, p.ProblemID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// If the requested page lies past the end of the result set, query total count cleanly.
	if len(items) == 0 && page > 1 {
		countArgs := args[:len(args)-2]
		if err := r.db.QueryRowContext(ctx, countSQL, countArgs...).Scan(&totalCount); err != nil {
			return nil, err
		}
	}

	if len(problemIDs) > 0 {
		tagsMap, err := r.loadTagsForProblemIDs(ctx, problemIDs)
		if err != nil {
			return nil, err
		}
		for i := range items {
			if tags := tagsMap[items[i].ProblemID]; tags != nil {
				items[i].Tags = tags
			}
		}
	}

	totalPages := 0
	if totalCount > 0 {
		totalPages = (totalCount + limit - 1) / limit
	}

	return &model.PaginatedProblemsResponse{
		Items: items,
		Pagination: model.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      totalCount,
			TotalPages: totalPages,
		},
	}, nil
}

func (r *ProblemRepository) loadTagsForProblemIDs(ctx context.Context, problemIDs []int64) (map[int64][]string, error) {
	result := make(map[int64][]string, len(problemIDs))
	if len(problemIDs) == 0 {
		return result, nil
	}

	placeholders := make([]string, len(problemIDs))
	args := make([]any, len(problemIDs))
	for i, id := range problemIDs {
		placeholders[i] = fmt.Sprintf("@p%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT pt.problem_id, t.tag_name
		FROM dbo.problem_tags pt
		INNER JOIN dbo.tags t ON t.tag_id = pt.tag_id
		WHERE pt.problem_id IN (%s)
		ORDER BY t.tag_name ASC
	`, strings.Join(placeholders, ", "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var problemID int64
		var tagName string
		if err := rows.Scan(&problemID, &tagName); err != nil {
			return nil, err
		}
		result[problemID] = append(result[problemID], tagName)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// GetProblemUserStatus returns the viewer's solve status for a single problem when username is valid.
func (r *ProblemRepository) GetProblemUserStatus(ctx context.Context, problemID int64, username string) (*string, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	cleanUser := strings.TrimSpace(username)
	if cleanUser == "" {
		return nil, nil
	}

	var status sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT CASE
			WHEN upp.is_solved = 1 THEN 'solved'
			WHEN upp.attempt_count > 0 THEN 'attempted'
			ELSE 'unattempted'
		END AS user_status
		FROM dbo.users u
		LEFT JOIN dbo.user_problem_progress upp
		       ON upp.user_id = u.user_id AND upp.problem_id = @p1
		WHERE LOWER(u.username) = LOWER(@p2)
	`, problemID, cleanUser).Scan(&status)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return nullStrToPtr(status), nil
}

// GetAllTags returns all problem tags ordered alphabetically with approved problem counts.
func (r *ProblemRepository) GetAllTags(ctx context.Context) ([]TagSummary, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT t.tag_id, t.tag_name, COUNT(p.problem_id) AS problem_count
		FROM dbo.tags t
		LEFT JOIN dbo.problem_tags pt ON pt.tag_id = t.tag_id
		LEFT JOIN dbo.problems p ON p.problem_id = pt.problem_id AND p.status = 'approved'
		GROUP BY t.tag_id, t.tag_name
		ORDER BY t.tag_name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make([]TagSummary, 0)
	for rows.Next() {
		var item TagSummary
		if err := rows.Scan(&item.TagID, &item.TagName, &item.ProblemCount); err != nil {
			return nil, err
		}
		tags = append(tags, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tags, nil
}

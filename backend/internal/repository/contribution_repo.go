package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	mssql "github.com/microsoft/go-mssqldb"
)

// Domain errors for community problem contributions.
var (
	ErrAuthorNotFound              = errors.New("author user not found")
	ErrContributionAlreadyReviewed = errors.New("contribution has already been reviewed")
	ErrDuplicateProblemCode        = errors.New("problem code already exists")
)

// ContributionRepository handles persistence for community problem contributions.
type ContributionRepository struct {
	db *sql.DB
}

func NewContributionRepository(db *sql.DB) *ContributionRepository {
	return &ContributionRepository{db: db}
}

func resolveUserIDCaseInsensitive(ctx context.Context, q dbQuerier, username string) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `
		SELECT TOP 1 user_id
		FROM dbo.users
		WHERE LOWER(username) = LOWER(@p1)
	`, strings.TrimSpace(username)).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrAuthorNotFound
		}
		return 0, err
	}
	return id, nil
}

func isUniqueConstraintErr(err error) bool {
	var sqlErr mssql.Error
	if errors.As(err, &sqlErr) {
		return sqlErr.Number == 2627 || sqlErr.Number == 2601
	}
	return false
}

// CreateContribution stores a new problem contribution with pending status.
func (r *ContributionRepository) CreateContribution(ctx context.Context, authorUsername string, req model.ProblemContributionRequest) (*model.ProblemContribution, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	var problemID int64
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		authorID, err := resolveUserIDCaseInsensitive(ctx, tx, authorUsername)
		if err != nil {
			return err
		}

		nowUnix := time.Now().UTC().UnixNano()
		code := strings.TrimSpace(req.ProblemCode)
		if code == "" {
			code = fmt.Sprintf("P-CONT-%d", nowUnix%100000000)
		}
		slug := fmt.Sprintf("%s-%d", slugify(req.Title), nowUnix%1000000)
		if len(slug) > 255 {
			slug = slug[:255]
		}

		timeLimit := req.TimeLimitMS
		if timeLimit <= 0 {
			timeLimit = 2000
		}
		memLimit := req.MemoryLimitMB
		if memLimit <= 0 {
			memLimit = 256
		}

		err = tx.QueryRowContext(ctx, `
			INSERT INTO dbo.problems (
				problem_code, slug, title, statement, input_format, output_format,
				constraints, difficulty_rating, target_division, time_limit_ms,
				memory_limit_mb, created_by, status
			)
			OUTPUT INSERTED.problem_id
			VALUES (
				@p1, @p2, @p3, @p4, NULLIF(@p5, ''), NULLIF(@p6, ''),
				NULLIF(@p7, ''), @p8, NULLIF(@p9, ''), @p10,
				@p11, @p12, 'pending'
			)
		`,
			code, slug, req.Title, req.Statement, req.InputFormat, req.OutputFormat,
			req.Constraints, req.DifficultyRating, req.TargetDivision, timeLimit,
			memLimit, authorID,
		).Scan(&problemID)
		if err != nil {
			if isUniqueConstraintErr(err) {
				return ErrDuplicateProblemCode
			}
			return err
		}

		examples := make([]model.ProblemExampleInput, 0, len(req.Examples)+1)
		if len(req.Examples) > 0 {
			examples = append(examples, req.Examples...)
		} else if strings.TrimSpace(req.SampleInput) != "" || strings.TrimSpace(req.SampleOutput) != "" {
			examples = append(examples, model.ProblemExampleInput{
				InputData:      req.SampleInput,
				ExpectedOutput: req.SampleOutput,
			})
		}

		for i, ex := range examples {
			var expl any
			if ex.Explanation != nil && strings.TrimSpace(*ex.Explanation) != "" {
				expl = strings.TrimSpace(*ex.Explanation)
			}
			_, err = tx.ExecContext(ctx, `
				INSERT INTO dbo.problem_examples (problem_id, input_data, expected_output, explanation, display_order)
				VALUES (@p1, @p2, @p3, @p4, @p5)
			`, problemID, ex.InputData, ex.ExpectedOutput, expl, i+1)
			if err != nil {
				return err
			}
		}

		seenTags := make(map[int]struct{})
		for _, rawTag := range req.Tags {
			clean := strings.TrimSpace(rawTag)
			if clean == "" {
				continue
			}
			tagID, err := ensureTagID(ctx, tx, clean)
			if err != nil {
				return err
			}
			if _, exists := seenTags[tagID]; exists {
				continue
			}
			seenTags[tagID] = struct{}{}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO dbo.problem_tags (problem_id, tag_id)
				VALUES (@p1, @p2)
			`, problemID, tagID); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return r.GetContributionByIdentifier(ctx, fmt.Sprintf("%d", problemID))
}

// GetContributionByIdentifier retrieves a problem contribution by ID, code, or slug.
func (r *ContributionRepository) GetContributionByIdentifier(ctx context.Context, idOrCode string) (*model.ProblemContribution, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	var c model.ProblemContribution
	var inputFmt, outputFmt, constraints, division sql.NullString
	var difficulty sql.NullInt64
	var authorRating sql.NullInt64
	var createdAt, updatedAt time.Time

	err := r.db.QueryRowContext(ctx, `
		SELECT TOP 1
			p.problem_id,
			p.problem_code,
			p.slug,
			p.title,
			p.statement,
			p.input_format,
			p.output_format,
			p.constraints,
			p.difficulty_rating,
			p.target_division,
			p.time_limit_ms,
			p.memory_limit_mb,
			p.status,
			u.username AS author,
			u.rating AS author_rating,
			p.created_at,
			p.updated_at
		FROM dbo.problems p
		INNER JOIN dbo.users u ON u.user_id = p.created_by
		WHERE p.problem_code = @p1 OR p.slug = @p1 OR p.problem_id = TRY_CAST(@p1 AS BIGINT)
	`, strings.TrimSpace(idOrCode)).Scan(
		&c.ProblemID,
		&c.ProblemCode,
		&c.Slug,
		&c.Title,
		&c.Statement,
		&inputFmt,
		&outputFmt,
		&constraints,
		&difficulty,
		&division,
		&c.TimeLimitMS,
		&c.MemoryLimitMB,
		&c.Status,
		&c.Author,
		&authorRating,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	c.InputFormat = nullStrToPtr(inputFmt)
	c.OutputFormat = nullStrToPtr(outputFmt)
	c.Constraints = nullStrToPtr(constraints)
	c.DifficultyRating = nullInt64ToPtr(difficulty)
	c.TargetDivision = nullStrToPtr(division)
	c.AuthorRating = nullIntPtr(authorRating)
	c.CreatedAt = formatTimeISO(createdAt)
	c.UpdatedAt = formatTimeISO(updatedAt)

	tags, err := r.loadTagsForProblem(ctx, c.ProblemID)
	if err != nil {
		return nil, err
	}
	c.Tags = tags

	examples, err := r.loadExamplesForProblem(ctx, c.ProblemID)
	if err != nil {
		return nil, err
	}
	c.Examples = examples

	return &c, nil
}

// ListContributions returns paginated problem contributions filtered by status, author, or search text.
func (r *ContributionRepository) ListContributions(ctx context.Context, params model.ContributionQueryParams) (*model.PaginatedContributionsResponse, error) {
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

	var where []string
	args := make([]any, 0, 6)
	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("@p%d", len(args))
	}

	status := strings.ToLower(strings.TrimSpace(params.Status))
	if status != "" && status != "all" {
		ref := addArg(status)
		where = append(where, "p.status = "+ref)
	}

	if author := strings.TrimSpace(params.Author); author != "" {
		ref := addArg(author)
		where = append(where, "LOWER(u.username) = LOWER("+ref+")")
	}

	if q := strings.TrimSpace(params.Search); q != "" {
		likeRef := addArg("%" + escapeSQLLike(q) + "%")
		where = append(where, fmt.Sprintf(
			"(p.problem_code LIKE %s ESCAPE '\\' OR p.title LIKE %s ESCAPE '\\' OR p.statement LIKE %s ESCAPE '\\')",
			likeRef, likeRef, likeRef,
		))
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "WHERE " + strings.Join(where, " AND ")
	}

	countQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM dbo.problems p
		INNER JOIN dbo.users u ON u.user_id = p.created_by
		%s
	`, whereClause)

	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	offsetRef := addArg(offset)
	limitRef := addArg(limit)

	selectQuery := fmt.Sprintf(`
		SELECT
			p.problem_id,
			p.problem_code,
			p.slug,
			p.title,
			p.statement,
			p.input_format,
			p.output_format,
			p.constraints,
			p.difficulty_rating,
			p.target_division,
			p.time_limit_ms,
			p.memory_limit_mb,
			p.status,
			u.username AS author,
			u.rating AS author_rating,
			p.created_at,
			p.updated_at
		FROM dbo.problems p
		INNER JOIN dbo.users u ON u.user_id = p.created_by
		%s
		ORDER BY p.created_at DESC, p.problem_id DESC
		OFFSET %s ROWS FETCH NEXT %s ROWS ONLY
	`, whereClause, offsetRef, limitRef)

	rows, err := r.db.QueryContext(ctx, selectQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.ProblemContribution, 0)
	problemIDs := make([]int64, 0)

	for rows.Next() {
		var c model.ProblemContribution
		var inputFmt, outputFmt, constraints, division sql.NullString
		var difficulty, authorRating sql.NullInt64
		var createdAt, updatedAt time.Time

		if err := rows.Scan(
			&c.ProblemID,
			&c.ProblemCode,
			&c.Slug,
			&c.Title,
			&c.Statement,
			&inputFmt,
			&outputFmt,
			&constraints,
			&difficulty,
			&division,
			&c.TimeLimitMS,
			&c.MemoryLimitMB,
			&c.Status,
			&c.Author,
			&authorRating,
			&createdAt,
			&updatedAt,
		); err != nil {
			return nil, err
		}

		c.InputFormat = nullStrToPtr(inputFmt)
		c.OutputFormat = nullStrToPtr(outputFmt)
		c.Constraints = nullStrToPtr(constraints)
		c.DifficultyRating = nullInt64ToPtr(difficulty)
		c.TargetDivision = nullStrToPtr(division)
		c.AuthorRating = nullIntPtr(authorRating)
		c.CreatedAt = formatTimeISO(createdAt)
		c.UpdatedAt = formatTimeISO(updatedAt)
		c.Tags = []string{}

		items = append(items, c)
		problemIDs = append(problemIDs, c.ProblemID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(problemIDs) > 0 {
		tagMap, err := r.loadTagsForProblemIDs(ctx, problemIDs)
		if err != nil {
			return nil, err
		}
		for i := range items {
			if tags, ok := tagMap[items[i].ProblemID]; ok {
				items[i].Tags = tags
			}
		}
	}

	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(limit)))
	}

	return &model.PaginatedContributionsResponse{
		Items: items,
		Pagination: model.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// ReviewContribution transitions a pending contribution to approved or rejected.
func (r *ContributionRepository) ReviewContribution(ctx context.Context, idOrCode, newStatus string) (*model.ProblemContribution, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	var problemID int64
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var authorID int64
		var currentStatus string

		err := tx.QueryRowContext(ctx, `
			SELECT TOP 1 problem_id, created_by, status
			FROM dbo.problems
			WHERE problem_code = @p1 OR slug = @p1 OR problem_id = TRY_CAST(@p1 AS BIGINT)
		`, strings.TrimSpace(idOrCode)).Scan(&problemID, &authorID, &currentStatus)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}

		if !strings.EqualFold(currentStatus, "pending") {
			return ErrContributionAlreadyReviewed
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE dbo.problems
			SET status = @p2, updated_at = SYSDATETIMEOFFSET()
			WHERE problem_id = @p1
		`, problemID, newStatus); err != nil {
			return err
		}

		if newStatus == "approved" {
			if _, err := tx.ExecContext(ctx, `
				UPDATE dbo.users
				SET contribution_score = contribution_score + 1, updated_at = SYSDATETIMEOFFSET()
				WHERE user_id = @p1
			`, authorID); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return r.GetContributionByIdentifier(ctx, fmt.Sprintf("%d", problemID))
}

func (r *ContributionRepository) loadTagsForProblem(ctx context.Context, problemID int64) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.tag_name
		FROM dbo.problem_tags pt
		INNER JOIN dbo.tags t ON t.tag_id = pt.tag_id
		WHERE pt.problem_id = @p1
		ORDER BY t.tag_name ASC
	`, problemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make([]string, 0)
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

func (r *ContributionRepository) loadTagsForProblemIDs(ctx context.Context, ids []int64) (map[int64][]string, error) {
	if len(ids) == 0 {
		return map[int64][]string{}, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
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

	tagMap := make(map[int64][]string)
	for rows.Next() {
		var pid int64
		var tag string
		if err := rows.Scan(&pid, &tag); err != nil {
			return nil, err
		}
		tagMap[pid] = append(tagMap[pid], tag)
	}
	return tagMap, rows.Err()
}

func (r *ContributionRepository) loadExamplesForProblem(ctx context.Context, problemID int64) ([]model.ProblemExample, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT example_id, input_data, expected_output, explanation, display_order
		FROM dbo.problem_examples
		WHERE problem_id = @p1
		ORDER BY display_order ASC
	`, problemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	examples := make([]model.ProblemExample, 0)
	for rows.Next() {
		var ex model.ProblemExample
		var expl sql.NullString
		if err := rows.Scan(&ex.ExampleID, &ex.InputData, &ex.ExpectedOutput, &expl, &ex.DisplayOrder); err != nil {
			return nil, err
		}
		ex.Explanation = nullStrToPtr(expl)
		examples = append(examples, ex)
	}
	return examples, rows.Err()
}

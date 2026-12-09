package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

type ProblemRepository struct {
	db *sql.DB
}

func NewProblemRepository(db *sql.DB) *ProblemRepository {
	return &ProblemRepository{db: db}
}

func (r *ProblemRepository) loadProblemTagsMap(ctx context.Context) (map[int64][]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT pt.problem_id, t.tag_name
		FROM dbo.problem_tags pt
		INNER JOIN dbo.tags t ON t.tag_id = pt.tag_id
		ORDER BY t.tag_name
	`)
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

// GetAllProblems preserves the teammate's method signature while hydrating
// statement, author, tags, and submission counts for the Problems/Contribute/Admin pages.
func (r *ProblemRepository) GetAllProblems(ctx context.Context) ([]model.Problem, error) {
	return r.GetProblemsFiltered(ctx, "")
}

func (r *ProblemRepository) GetProblemsFiltered(ctx context.Context, statusFilter string) ([]model.Problem, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	query := `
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
			ISNULL(sc.total_subs, 0) AS submissions_count,
			ISNULL(sc.accepted_subs, 0) AS accepted_count
		FROM dbo.problems p
		INNER JOIN dbo.users u ON u.user_id = p.created_by
		OUTER APPLY (
			SELECT
				COUNT(*) AS total_subs,
				SUM(CASE WHEN s.verdict = 'AC' THEN 1 ELSE 0 END) AS accepted_subs
			FROM dbo.submissions s
			WHERE s.problem_id = p.problem_id
		) sc
		WHERE (@p1 = '' OR p.status = @p1)
		ORDER BY p.problem_id;
	`

	rows, err := r.db.QueryContext(ctx, query, statusFilter)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tagMap, err := r.loadProblemTagsMap(ctx)
	if err != nil {
		return nil, err
	}

	problems := make([]model.Problem, 0)
	for rows.Next() {
		var p model.Problem
		var problemCode, slug, title, statement, inputFmt, outputFmt, constraints sql.NullString
		var difficulty, timeLimit, memoryLimit sql.NullInt64
		var division, status, author sql.NullString
		var authorRating sql.NullInt64
		var createdAt sql.NullTime

		err := rows.Scan(
			&p.ProblemID,
			&problemCode,
			&slug,
			&title,
			&statement,
			&inputFmt,
			&outputFmt,
			&constraints,
			&difficulty,
			&division,
			&timeLimit,
			&memoryLimit,
			&status,
			&author,
			&authorRating,
			&createdAt,
			&p.SubmissionsCount,
			&p.AcceptedCount,
		)
		if err != nil {
			return nil, err
		}

		p.ProblemCode = nullStrToPtr(problemCode)
		p.Slug = nullStrToPtr(slug)
		p.Title = nullStrToPtr(title)
		p.Statement = nullStrToPtr(statement)
		p.InputFormat = nullStrToPtr(inputFmt)
		p.OutputFormat = nullStrToPtr(outputFmt)
		p.Constraints = nullStrToPtr(constraints)
		p.DifficultyRating = nullInt64ToPtr(difficulty)
		p.TargetDivision = nullStrToPtr(division)
		p.TimeLimitMS = nullInt64ToPtr(timeLimit)
		p.MemoryLimitMB = nullInt64ToPtr(memoryLimit)
		p.Status = nullStrToPtr(status)
		p.Author = nullStrToPtr(author)
		p.AuthorRating = nullIntPtr(authorRating)
		p.CreatedAt = nullTimeToPtr(createdAt)
		p.Tags = tagMap[p.ProblemID]
		if p.Tags == nil {
			p.Tags = []string{}
		}

		problems = append(problems, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return problems, nil
}

func (r *ProblemRepository) GetProblemByIdentifier(ctx context.Context, idOrCode string) (*model.Problem, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	query := `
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
			ISNULL(sc.total_subs, 0) AS submissions_count,
			ISNULL(sc.accepted_subs, 0) AS accepted_count
		FROM dbo.problems p
		INNER JOIN dbo.users u ON u.user_id = p.created_by
		OUTER APPLY (
			SELECT
				COUNT(*) AS total_subs,
				SUM(CASE WHEN s.verdict = 'AC' THEN 1 ELSE 0 END) AS accepted_subs
			FROM dbo.submissions s
			WHERE s.problem_id = p.problem_id
		) sc
		WHERE p.problem_code = @p1 OR p.slug = @p1 OR p.problem_id = TRY_CAST(@p1 AS BIGINT);
	`

	var p model.Problem
	var problemCode, slug, title, statement, inputFmt, outputFmt, constraints sql.NullString
	var difficulty, timeLimit, memoryLimit sql.NullInt64
	var division, status, author sql.NullString
	var authorRating sql.NullInt64
	var createdAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, idOrCode).Scan(
		&p.ProblemID,
		&problemCode,
		&slug,
		&title,
		&statement,
		&inputFmt,
		&outputFmt,
		&constraints,
		&difficulty,
		&division,
		&timeLimit,
		&memoryLimit,
		&status,
		&author,
		&authorRating,
		&createdAt,
		&p.SubmissionsCount,
		&p.AcceptedCount,
	)
	if err != nil {
		return nil, err
	}

	p.ProblemCode = nullStrToPtr(problemCode)
	p.Slug = nullStrToPtr(slug)
	p.Title = nullStrToPtr(title)
	p.Statement = nullStrToPtr(statement)
	p.InputFormat = nullStrToPtr(inputFmt)
	p.OutputFormat = nullStrToPtr(outputFmt)
	p.Constraints = nullStrToPtr(constraints)
	p.DifficultyRating = nullInt64ToPtr(difficulty)
	p.TargetDivision = nullStrToPtr(division)
	p.TimeLimitMS = nullInt64ToPtr(timeLimit)
	p.MemoryLimitMB = nullInt64ToPtr(memoryLimit)
	p.Status = nullStrToPtr(status)
	p.Author = nullStrToPtr(author)
	p.AuthorRating = nullIntPtr(authorRating)
	p.CreatedAt = nullTimeToPtr(createdAt)

	tagRows, err := r.db.QueryContext(ctx, `
		SELECT t.tag_name
		FROM dbo.problem_tags pt
		INNER JOIN dbo.tags t ON t.tag_id = pt.tag_id
		WHERE pt.problem_id = @p1
		ORDER BY t.tag_name
	`, p.ProblemID)
	if err != nil {
		return nil, err
	}
	defer tagRows.Close()

	p.Tags = []string{}
	for tagRows.Next() {
		var tag string
		if err := tagRows.Scan(&tag); err != nil {
			return nil, err
		}
		p.Tags = append(p.Tags, tag)
	}
	if err := tagRows.Err(); err != nil {
		return nil, err
	}

	exRows, err := r.db.QueryContext(ctx, `
		SELECT example_id, input_data, expected_output, explanation, display_order
		FROM dbo.problem_examples
		WHERE problem_id = @p1
		ORDER BY display_order ASC
	`, p.ProblemID)
	if err != nil {
		return nil, err
	}
	defer exRows.Close()

	p.Examples = []model.ProblemExample{}
	for exRows.Next() {
		var ex model.ProblemExample
		var expl sql.NullString
		if err := exRows.Scan(&ex.ExampleID, &ex.InputData, &ex.ExpectedOutput, &expl, &ex.DisplayOrder); err != nil {
			return nil, err
		}
		ex.Explanation = nullStrToPtr(expl)
		p.Examples = append(p.Examples, ex)
	}
	return &p, exRows.Err()
}

func (r *ProblemRepository) CreateProblem(ctx context.Context, req model.CreateProblemRequest) (*model.Problem, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	authorID, err := resolveUserID(ctx, tx, req.AuthorUsername)
	if err != nil {
		return nil, fmt.Errorf("author not found: %w", err)
	}

	code := strings.TrimSpace(req.ProblemCode)
	if code == "" {
		code = fmt.Sprintf("P-%d", time.Now().Unix()%100000)
	}
	slug := fmt.Sprintf("%s-%d", slugify(req.Title), time.Now().Unix()%10000)

	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "pending"
	}
	timeLimit := req.TimeLimitMS
	if timeLimit <= 0 {
		timeLimit = 2000
	}
	memLimit := req.MemoryLimitMB
	if memLimit <= 0 {
		memLimit = 256
	}

	var diffPtr *int
	if req.DifficultyRating > 0 {
		d := req.DifficultyRating
		diffPtr = &d
	}

	var problemID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO dbo.problems (
			problem_code, slug, title, statement, input_format, output_format,
			constraints, difficulty_rating, target_division, time_limit_ms,
			memory_limit_mb, created_by, status
		)
		OUTPUT INSERTED.problem_id
		VALUES (@p1, @p2, @p3, @p4, NULLIF(@p5, ''), NULLIF(@p6, ''), NULLIF(@p7, ''), @p8, NULLIF(@p9, ''), @p10, @p11, @p12, @p13)
	`,
		code, slug, req.Title, req.Statement, req.InputFormat, req.OutputFormat,
		req.Constraints, diffPtr, req.TargetDivision, timeLimit, memLimit, authorID, status,
	).Scan(&problemID)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(req.SampleInput) != "" || strings.TrimSpace(req.SampleOutput) != "" {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO dbo.problem_examples (problem_id, input_data, expected_output, display_order)
			VALUES (@p1, @p2, @p3, 1)
		`, problemID, req.SampleInput, req.SampleOutput)
		if err != nil {
			return nil, err
		}
	}

	seen := map[int]bool{}
	for _, t := range req.Tags {
		if strings.TrimSpace(t) == "" {
			continue
		}
		tagID, err := ensureTagID(ctx, tx, t)
		if err != nil {
			return nil, err
		}
		if seen[tagID] {
			continue
		}
		seen[tagID] = true
		if _, err := tx.ExecContext(ctx, `INSERT INTO dbo.problem_tags (problem_id, tag_id) VALUES (@p1, @p2)`, problemID, tagID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetProblemByIdentifier(ctx, code)
}

func (r *ProblemRepository) UpdateProblemStatus(ctx context.Context, idOrCode, status string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE dbo.problems
		SET status = @p2, updated_at = SYSDATETIMEOFFSET()
		WHERE problem_code = @p1 OR slug = @p1 OR problem_id = TRY_CAST(@p1 AS BIGINT)
	`, idOrCode, status)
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

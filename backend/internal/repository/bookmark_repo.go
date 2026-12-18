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
)

// BookmarkRepository handles persistence for user problem bookmarks.
type BookmarkRepository struct {
	db *sql.DB
}

func NewBookmarkRepository(db *sql.DB) *BookmarkRepository {
	return &BookmarkRepository{db: db}
}

// AddBookmark creates a bookmark for the given user and problem (idempotent if already bookmarked).
func (r *BookmarkRepository) AddBookmark(ctx context.Context, username, idOrCode string) (*model.BookmarkItem, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	var userID, problemID int64
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var err error
		userID, err = resolveUserIDCaseInsensitive(ctx, tx, username)
		if err != nil {
			if errors.Is(err, ErrAuthorNotFound) {
				return ErrNotFound
			}
			return err
		}

		problemID, err = resolveProblemID(ctx, tx, strings.TrimSpace(idOrCode))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}

		_, err = tx.ExecContext(ctx, `
			IF NOT EXISTS (SELECT 1 FROM dbo.bookmarks WHERE user_id = @p1 AND problem_id = @p2)
				INSERT INTO dbo.bookmarks (user_id, problem_id) VALUES (@p1, @p2);
		`, userID, problemID)
		return err
	})
	if err != nil {
		return nil, err
	}

	return r.getBookmarkItem(ctx, userID, problemID)
}

// RemoveBookmark deletes a user's bookmark for the specified problem.
func (r *BookmarkRepository) RemoveBookmark(ctx context.Context, username, idOrCode string) error {
	if r == nil || r.db == nil {
		return ErrNilDB
	}

	userID, err := resolveUserIDCaseInsensitive(ctx, r.db, username)
	if err != nil {
		if errors.Is(err, ErrAuthorNotFound) {
			return ErrNotFound
		}
		return err
	}

	problemID, err := resolveProblemID(ctx, r.db, strings.TrimSpace(idOrCode))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	res, err := r.db.ExecContext(ctx, `
		DELETE FROM dbo.bookmarks
		WHERE user_id = @p1 AND problem_id = @p2
	`, userID, problemID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// GetBookmarkStatus checks whether a user has bookmarked a given problem.
func (r *BookmarkRepository) GetBookmarkStatus(ctx context.Context, username, idOrCode string) (*model.BookmarkStatusResponse, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	userID, err := resolveUserIDCaseInsensitive(ctx, r.db, username)
	if err != nil {
		if errors.Is(err, ErrAuthorNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var problemID int64
	var problemCode string
	err = r.db.QueryRowContext(ctx, `
		SELECT TOP 1 problem_id, problem_code
		FROM dbo.problems
		WHERE problem_code = @p1 OR slug = @p1 OR problem_id = TRY_CAST(@p1 AS BIGINT)
	`, strings.TrimSpace(idOrCode)).Scan(&problemID, &problemCode)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var createdAt sql.NullTime
	err = r.db.QueryRowContext(ctx, `
		SELECT created_at
		FROM dbo.bookmarks
		WHERE user_id = @p1 AND problem_id = @p2
	`, userID, problemID).Scan(&createdAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	return &model.BookmarkStatusResponse{
		ProblemID:    problemID,
		ProblemCode:  problemCode,
		Bookmarked:   createdAt.Valid,
		BookmarkedAt: nullTimeToPtr(createdAt),
	}, nil
}

// ListBookmarks returns paginated bookmarked problems for a specific user.
func (r *BookmarkRepository) ListBookmarks(ctx context.Context, username string, page, limit int) (*model.PaginatedBookmarksResponse, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	userID, err := resolveUserIDCaseInsensitive(ctx, r.db, username)
	if err != nil {
		if errors.Is(err, ErrAuthorNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM dbo.bookmarks b
		WHERE b.user_id = @p1
	`, userID).Scan(&total); err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			p.problem_id,
			p.problem_code,
			p.slug,
			p.title,
			p.difficulty_rating,
			p.target_division,
			p.status,
			b.created_at
		FROM dbo.bookmarks b
		INNER JOIN dbo.problems p ON p.problem_id = b.problem_id
		WHERE b.user_id = @p1
		ORDER BY b.created_at DESC, p.problem_id DESC
		OFFSET @p2 ROWS FETCH NEXT @p3 ROWS ONLY
	`, userID, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.BookmarkItem, 0)
	problemIDs := make([]int64, 0)
	for rows.Next() {
		var item model.BookmarkItem
		var difficulty sql.NullInt64
		var division sql.NullString
		var bookmarkedAt time.Time

		if err := rows.Scan(
			&item.ProblemID,
			&item.ProblemCode,
			&item.Slug,
			&item.Title,
			&difficulty,
			&division,
			&item.Status,
			&bookmarkedAt,
		); err != nil {
			return nil, err
		}

		item.DifficultyRating = nullInt64ToPtr(difficulty)
		item.TargetDivision = nullStrToPtr(division)
		item.BookmarkedAt = formatTimeISO(bookmarkedAt)
		item.Tags = []string{}

		items = append(items, item)
		problemIDs = append(problemIDs, item.ProblemID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(problemIDs) > 0 {
		tagMap, err := r.loadTagsForBookmarks(ctx, problemIDs)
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

	return &model.PaginatedBookmarksResponse{
		Items: items,
		Pagination: model.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (r *BookmarkRepository) getBookmarkItem(ctx context.Context, userID, problemID int64) (*model.BookmarkItem, error) {
	var item model.BookmarkItem
	var difficulty sql.NullInt64
	var division sql.NullString
	var bookmarkedAt time.Time

	err := r.db.QueryRowContext(ctx, `
		SELECT
			p.problem_id,
			p.problem_code,
			p.slug,
			p.title,
			p.difficulty_rating,
			p.target_division,
			p.status,
			b.created_at
		FROM dbo.bookmarks b
		INNER JOIN dbo.problems p ON p.problem_id = b.problem_id
		WHERE b.user_id = @p1 AND b.problem_id = @p2
	`, userID, problemID).Scan(
		&item.ProblemID,
		&item.ProblemCode,
		&item.Slug,
		&item.Title,
		&difficulty,
		&division,
		&item.Status,
		&bookmarkedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	item.DifficultyRating = nullInt64ToPtr(difficulty)
	item.TargetDivision = nullStrToPtr(division)
	item.BookmarkedAt = formatTimeISO(bookmarkedAt)

	tagMap, err := r.loadTagsForBookmarks(ctx, []int64{problemID})
	if err != nil {
		return nil, err
	}
	item.Tags = tagMap[problemID]
	if item.Tags == nil {
		item.Tags = []string{}
	}
	return &item, nil
}

func (r *BookmarkRepository) loadTagsForBookmarks(ctx context.Context, ids []int64) (map[int64][]string, error) {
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

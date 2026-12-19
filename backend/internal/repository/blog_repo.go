package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

type BlogRepository struct {
	db *sql.DB
}

func NewBlogRepository(db *sql.DB) *BlogRepository {
	return &BlogRepository{db: db}
}

func (r *BlogRepository) loadBlogTagsForIDs(ctx context.Context, blogIDs []int64) (map[int64][]string, error) {
	m := make(map[int64][]string)
	if len(blogIDs) == 0 {
		return m, nil
	}

	placeholders := make([]string, len(blogIDs))
	args := make([]any, len(blogIDs))
	for i, id := range blogIDs {
		placeholders[i] = fmt.Sprintf("@p%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT bt.blog_id, t.tag_name
		FROM dbo.blog_tags bt
		INNER JOIN dbo.tags t ON t.tag_id = bt.tag_id
		WHERE bt.blog_id IN (%s)
		ORDER BY t.tag_name ASC
	`, strings.Join(placeholders, ", "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var bid int64
		var tag string
		if err := rows.Scan(&bid, &tag); err != nil {
			return nil, err
		}
		m[bid] = append(m[bid], tag)
	}
	return m, rows.Err()
}

// ListBlogs returns paginated blogs filtered by status, category, author, or search query.
func (r *BlogRepository) ListBlogs(ctx context.Context, params model.BlogQueryParams) (*model.PaginatedBlogsResponse, error) {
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

	var args []any
	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("@p%d", len(args))
	}

	var where []string
	if st := strings.TrimSpace(params.Status); st != "" {
		ref := addArg(st)
		where = append(where, "LOWER(b.status) = LOWER("+ref+")")
	}
	if cat := strings.TrimSpace(params.Category); cat != "" && !strings.EqualFold(cat, "all") {
		ref := addArg(cat)
		where = append(where, "LOWER(b.category) = LOWER("+ref+")")
	}
	if author := strings.TrimSpace(params.Author); author != "" {
		ref := addArg(author)
		where = append(where, "LOWER(u.username) = LOWER("+ref+")")
	}
	if q := strings.TrimSpace(params.Search); q != "" {
		likeRef := addArg("%" + escapeSQLLike(q) + "%")
		where = append(where, fmt.Sprintf(
			"(b.title LIKE %s ESCAPE '\\' OR ISNULL(b.summary, '') LIKE %s ESCAPE '\\')",
			likeRef, likeRef,
		))
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "WHERE " + strings.Join(where, " AND ")
	}

	offset := (page - 1) * limit
	offsetRef := addArg(offset)
	limitRef := addArg(limit)
	viewerRef := addArg(params.ViewerUserID)

	query := fmt.Sprintf(`
		SELECT
			b.blog_id,
			b.author_id,
			u.username AS author,
			u.rating AS author_rating,
			up.avatar_url AS author_avatar,
			b.contest_id,
			b.title,
			b.category,
			b.summary,
			b.content,
			b.status,
			b.published_at,
			b.created_at,
			b.updated_at,
			ISNULL((SELECT COUNT(*) FROM dbo.blog_comments bc WHERE bc.blog_id = b.blog_id), 0) AS comments_count,
			ISNULL((SELECT COUNT(*) FROM dbo.blog_likes bl WHERE bl.blog_id = b.blog_id), 0) AS likes_count,
			CASE WHEN %s > 0 AND EXISTS (
				SELECT 1 FROM dbo.blog_likes bl2 WHERE bl2.blog_id = b.blog_id AND bl2.user_id = %s
			) THEN CAST(1 AS BIT) ELSE CAST(0 AS BIT) END AS liked_by_me,
			COUNT(*) OVER() AS total_count
		FROM dbo.blogs b
		INNER JOIN dbo.users u ON u.user_id = b.author_id
		LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		%s
		ORDER BY ISNULL(b.published_at, b.created_at) DESC, b.blog_id DESC
		OFFSET %s ROWS FETCH NEXT %s ROWS ONLY
	`, viewerRef, viewerRef, whereClause, offsetRef, limitRef)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	blogs := make([]model.Blog, 0, limit)
	blogIDs := make([]int64, 0, limit)
	totalCount := 0

	for rows.Next() {
		var b model.Blog
		var avatar, summary sql.NullString
		var contestID sql.NullInt64
		var pubAt sql.NullTime
		var createdAt, updatedAt time.Time

		if err := rows.Scan(
			&b.BlogID, &b.AuthorID, &b.Author, &b.AuthorRating, &avatar,
			&contestID, &b.Title, &b.Category, &summary, &b.Content, &b.Status,
			&pubAt, &createdAt, &updatedAt, &b.CommentsCount, &b.LikesCount, &b.LikedByMe, &totalCount,
		); err != nil {
			return nil, err
		}

		b.AuthorAvatar = nullStrToPtr(avatar)
		b.ContestID = nullInt64ToPtr(contestID)
		b.Summary = nullStrToPtr(summary)
		b.PublishedAt = nullTimeToPtr(pubAt)
		b.CreatedAt = formatTimeISO(createdAt)
		b.UpdatedAt = formatTimeISO(updatedAt)
		b.Tags = []string{}
		blogs = append(blogs, b)
		blogIDs = append(blogIDs, b.BlogID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(blogs) == 0 && page > 1 {
		countArgs := args[:len(args)-3]
		countQuery := fmt.Sprintf(`
			SELECT COUNT(*)
			FROM dbo.blogs b
			INNER JOIN dbo.users u ON u.user_id = b.author_id
			%s
		`, whereClause)
		if err := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&totalCount); err != nil {
			return nil, err
		}
	}

	tagMap, err := r.loadBlogTagsForIDs(ctx, blogIDs)
	if err != nil {
		return nil, err
	}
	for i := range blogs {
		if tags := tagMap[blogs[i].BlogID]; tags != nil {
			blogs[i].Tags = tags
		}
	}

	totalPages := 0
	if totalCount > 0 {
		totalPages = (totalCount + limit - 1) / limit
	}

	return &model.PaginatedBlogsResponse{
		Items: blogs,
		Pagination: model.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      totalCount,
			TotalPages: totalPages,
		},
	}, nil
}

// GetBlogByID retrieves a single blog post with its tags and recent comments.
func (r *BlogRepository) GetBlogByID(ctx context.Context, blogID int64) (*model.Blog, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	var b model.Blog
	var avatar, summary sql.NullString
	var contestID sql.NullInt64
	var pubAt sql.NullTime
	var createdAt, updatedAt time.Time

	err := r.db.QueryRowContext(ctx, `
		SELECT
			b.blog_id,
			b.author_id,
			u.username AS author,
			u.rating AS author_rating,
			up.avatar_url AS author_avatar,
			b.contest_id,
			b.title,
			b.category,
			b.summary,
			b.content,
			b.status,
			b.published_at,
			b.created_at,
			b.updated_at,
			ISNULL((SELECT COUNT(*) FROM dbo.blog_comments bc WHERE bc.blog_id = b.blog_id), 0) AS comments_count,
			ISNULL((SELECT COUNT(*) FROM dbo.blog_likes bl WHERE bl.blog_id = b.blog_id), 0) AS likes_count
		FROM dbo.blogs b
		INNER JOIN dbo.users u ON u.user_id = b.author_id
		LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		WHERE b.blog_id = @p1
	`, blogID).Scan(
		&b.BlogID, &b.AuthorID, &b.Author, &b.AuthorRating, &avatar,
		&contestID, &b.Title, &b.Category, &summary, &b.Content, &b.Status,
		&pubAt, &createdAt, &updatedAt, &b.CommentsCount, &b.LikesCount,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	b.AuthorAvatar = nullStrToPtr(avatar)
	b.ContestID = nullInt64ToPtr(contestID)
	b.Summary = nullStrToPtr(summary)
	b.PublishedAt = nullTimeToPtr(pubAt)
	b.CreatedAt = formatTimeISO(createdAt)
	b.UpdatedAt = formatTimeISO(updatedAt)

	tagMap, err := r.loadBlogTagsForIDs(ctx, []int64{b.BlogID})
	if err != nil {
		return nil, err
	}
	b.Tags = tagMap[b.BlogID]
	if b.Tags == nil {
		b.Tags = []string{}
	}

	commentsResp, err := r.ListBlogComments(ctx, b.BlogID, 1, 50)
	if err != nil {
		return nil, err
	}
	b.Comments = commentsResp.Items
	return &b, nil
}

func replaceBlogTagsTx(ctx context.Context, tx *sql.Tx, blogID int64, tags []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM dbo.blog_tags WHERE blog_id = @p1`, blogID); err != nil {
		return err
	}
	seen := make(map[int]bool)
	for _, t := range tags {
		if strings.TrimSpace(t) == "" {
			continue
		}
		tagID, err := ensureTagID(ctx, tx, t)
		if err != nil {
			return err
		}
		if seen[tagID] {
			continue
		}
		seen[tagID] = true
		if _, err := tx.ExecContext(ctx, `INSERT INTO dbo.blog_tags (blog_id, tag_id) VALUES (@p1, @p2)`, blogID, tagID); err != nil {
			return err
		}
	}
	return nil
}

// CreateBlog creates a new blog post owned by authorID. Non-admins always start in 'pending' status.
func (r *BlogRepository) CreateBlog(ctx context.Context, authorID int64, isAdmin bool, req model.CreateBlogRequest) (*model.Blog, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	status := "pending"
	if isAdmin && strings.TrimSpace(req.Status) != "" {
		status = strings.ToLower(strings.TrimSpace(req.Status))
	}

	var publishedAt *time.Time
	if status == "approved" {
		now := time.Now().UTC()
		publishedAt = &now
	}

	var blogID int64
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO dbo.blogs (author_id, contest_id, title, category, summary, content, status, published_at)
			OUTPUT INSERTED.blog_id
			VALUES (@p1, @p2, @p3, @p4, NULLIF(@p5, ''), @p6, @p7, @p8)
		`, authorID, req.ContestID, strings.TrimSpace(req.Title), strings.TrimSpace(req.Category),
			strings.TrimSpace(req.Summary), strings.TrimSpace(req.Content), status, publishedAt,
		).Scan(&blogID); err != nil {
			return err
		}

		return replaceBlogTagsTx(ctx, tx, blogID, req.Tags)
	})
	if err != nil {
		return nil, err
	}

	return r.GetBlogByID(ctx, blogID)
}

// UpdateBlog updates a blog post after verifying ownership (author or Admin).
func (r *BlogRepository) UpdateBlog(ctx context.Context, blogID, actorUserID int64, isAdmin bool, req model.UpdateBlogRequest) (*model.Blog, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var authorID int64
		var currentStatus string
		err := tx.QueryRowContext(ctx, `
			SELECT author_id, status
			FROM dbo.blogs WITH (UPDLOCK, HOLDLOCK)
			WHERE blog_id = @p1
		`, blogID).Scan(&authorID, &currentStatus)
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		if err != nil {
			return err
		}

		if !isAdmin && authorID != actorUserID {
			return ErrForbidden
		}

		nextStatus := currentStatus
		if req.Status != nil {
			if !isAdmin {
				return ErrForbidden
			}
			nextStatus = strings.ToLower(strings.TrimSpace(*req.Status))
		}

		var title, category, summary, content *string
		if req.Title != nil {
			v := strings.TrimSpace(*req.Title)
			title = &v
		}
		if req.Category != nil {
			v := strings.TrimSpace(*req.Category)
			category = &v
		}
		if req.Summary != nil {
			v := strings.TrimSpace(*req.Summary)
			summary = &v
		}
		if req.Content != nil {
			v := strings.TrimSpace(*req.Content)
			content = &v
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE dbo.blogs
			SET contest_id   = COALESCE(@p2, contest_id),
			    title        = COALESCE(@p3, title),
			    category     = COALESCE(@p4, category),
			    summary      = CASE WHEN @p5 IS NULL THEN summary ELSE NULLIF(@p5, '') END,
			    content      = COALESCE(@p6, content),
			    status       = @p7,
			    published_at = CASE WHEN @p7 = 'approved' AND published_at IS NULL THEN SYSDATETIMEOFFSET() ELSE published_at END,
			    updated_at   = SYSDATETIMEOFFSET()
			WHERE blog_id = @p1
		`, blogID, req.ContestID, title, category, summary, content, nextStatus); err != nil {
			return err
		}

		if req.HasTags {
			if err := replaceBlogTagsTx(ctx, tx, blogID, req.Tags); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return r.GetBlogByID(ctx, blogID)
}

// UpdateBlogStatus updates a blog's moderation status (Admin only at handler level).
func (r *BlogRepository) UpdateBlogStatus(ctx context.Context, blogID int64, status string) error {
	if r == nil || r.db == nil {
		return ErrNilDB
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE dbo.blogs
		SET status = @p2,
		    published_at = CASE WHEN @p2 = 'approved' AND published_at IS NULL THEN SYSDATETIMEOFFSET() ELSE published_at END,
		    updated_at = SYSDATETIMEOFFSET()
		WHERE blog_id = @p1
	`, blogID, strings.ToLower(strings.TrimSpace(status)))
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteBlog deletes a blog post after verifying ownership (author or Admin).
func (r *BlogRepository) DeleteBlog(ctx context.Context, blogID, actorUserID int64, isAdmin bool) error {
	if r == nil || r.db == nil {
		return ErrNilDB
	}

	return WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var authorID int64
		err := tx.QueryRowContext(ctx, `
			SELECT author_id
			FROM dbo.blogs WITH (UPDLOCK, HOLDLOCK)
			WHERE blog_id = @p1
		`, blogID).Scan(&authorID)
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		if err != nil {
			return err
		}

		if !isAdmin && authorID != actorUserID {
			return ErrForbidden
		}

		_, err = tx.ExecContext(ctx, `DELETE FROM dbo.blogs WHERE blog_id = @p1`, blogID)
		return err
	})
}

// ListBlogComments returns paginated comments for a blog post.
func (r *BlogRepository) ListBlogComments(ctx context.Context, blogID int64, page, limit int) (*model.PaginatedCommentsResponse, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	var exists int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.blogs WHERE blog_id = @p1`, blogID).Scan(&exists); err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, ErrNotFound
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
	offset := (page - 1) * limit

	rows, err := r.db.QueryContext(ctx, `
		SELECT bc.comment_id, bc.blog_id, bc.user_id, u.username, u.rating,
		       up.avatar_url, bc.content, bc.upvotes_count, bc.created_at, bc.updated_at,
		       COUNT(*) OVER() AS total_count
		FROM dbo.blog_comments bc
		INNER JOIN dbo.users u ON u.user_id = bc.user_id
		LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		WHERE bc.blog_id = @p1
		ORDER BY bc.created_at DESC, bc.comment_id DESC
		OFFSET @p2 ROWS FETCH NEXT @p3 ROWS ONLY
	`, blogID, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments := make([]model.BlogComment, 0, limit)
	totalCount := 0
	for rows.Next() {
		var c model.BlogComment
		var avatar sql.NullString
		var createdAt, updatedAt time.Time
		if err := rows.Scan(
			&c.CommentID, &c.BlogID, &c.UserID, &c.Author, &c.AuthorRating,
			&avatar, &c.Content, &c.UpvotesCount, &createdAt, &updatedAt, &totalCount,
		); err != nil {
			return nil, err
		}
		c.AuthorAvatar = nullStrToPtr(avatar)
		c.CreatedAt = formatTimeISO(createdAt)
		c.UpdatedAt = formatTimeISO(updatedAt)
		comments = append(comments, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(comments) == 0 && page > 1 {
		if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.blog_comments WHERE blog_id = @p1`, blogID).Scan(&totalCount); err != nil {
			return nil, err
		}
	}

	totalPages := 0
	if totalCount > 0 {
		totalPages = (totalCount + limit - 1) / limit
	}

	return &model.PaginatedCommentsResponse{
		Items: comments,
		Pagination: model.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      totalCount,
			TotalPages: totalPages,
		},
	}, nil
}

// AddComment inserts a comment on an existing blog post for the authenticated userID.
func (r *BlogRepository) AddComment(ctx context.Context, blogID, userID int64, content string) (*model.BlogComment, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	var exists int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.blogs WHERE blog_id = @p1`, blogID).Scan(&exists); err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, ErrNotFound
	}

	var commentID int64
	if err := r.db.QueryRowContext(ctx, `
		INSERT INTO dbo.blog_comments (blog_id, user_id, content)
		OUTPUT INSERTED.comment_id
		VALUES (@p1, @p2, @p3)
	`, blogID, userID, strings.TrimSpace(content)).Scan(&commentID); err != nil {
		return nil, err
	}

	var c model.BlogComment
	var avatar sql.NullString
	var createdAt, updatedAt time.Time
	err := r.db.QueryRowContext(ctx, `
		SELECT bc.comment_id, bc.blog_id, bc.user_id, u.username, u.rating,
		       up.avatar_url, bc.content, bc.upvotes_count, bc.created_at, bc.updated_at
		FROM dbo.blog_comments bc
		INNER JOIN dbo.users u ON u.user_id = bc.user_id
		LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		WHERE bc.comment_id = @p1
	`, commentID).Scan(
		&c.CommentID, &c.BlogID, &c.UserID, &c.Author, &c.AuthorRating,
		&avatar, &c.Content, &c.UpvotesCount, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	c.AuthorAvatar = nullStrToPtr(avatar)
	c.CreatedAt = formatTimeISO(createdAt)
	c.UpdatedAt = formatTimeISO(updatedAt)
	return &c, nil
}

// DeleteComment removes a comment after verifying ownership (comment author or Admin).
func (r *BlogRepository) DeleteComment(ctx context.Context, blogID, commentID, actorUserID int64, isAdmin bool) error {
	if r == nil || r.db == nil {
		return ErrNilDB
	}

	return WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var ownerID int64
		err := tx.QueryRowContext(ctx, `
			SELECT user_id
			FROM dbo.blog_comments WITH (UPDLOCK, HOLDLOCK)
			WHERE comment_id = @p1 AND blog_id = @p2
		`, commentID, blogID).Scan(&ownerID)
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		if err != nil {
			return err
		}

		if !isAdmin && ownerID != actorUserID {
			return ErrForbidden
		}

		_, err = tx.ExecContext(ctx, `
			DELETE FROM dbo.blog_comments WHERE comment_id = @p1 AND blog_id = @p2
		`, commentID, blogID)
		return err
	})
}

// IsBlogLikedByUser reports whether the given user has liked the specified blog.
func (r *BlogRepository) IsBlogLikedByUser(ctx context.Context, blogID, userID int64) (bool, error) {
	if r == nil || r.db == nil || userID <= 0 {
		return false, nil
	}
	var count int
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM dbo.blog_likes WHERE blog_id = @p1 AND user_id = @p2
	`, blogID, userID).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetLikedCommentIDs returns the set of comment IDs in a blog liked by the given user.
func (r *BlogRepository) GetLikedCommentIDs(ctx context.Context, blogID, userID int64) (map[int64]bool, error) {
	liked := make(map[int64]bool)
	if r == nil || r.db == nil || userID <= 0 {
		return liked, nil
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT bcl.comment_id
		FROM dbo.blog_comment_likes bcl
		INNER JOIN dbo.blog_comments bc ON bc.comment_id = bcl.comment_id
		WHERE bc.blog_id = @p1 AND bcl.user_id = @p2
	`, blogID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int64
		if err := rows.Scan(&cid); err != nil {
			return nil, err
		}
		liked[cid] = true
	}
	return liked, rows.Err()
}

// ToggleBlogLike toggles a user's like on a blog post atomically and prevents duplicate likes.
func (r *BlogRepository) ToggleBlogLike(ctx context.Context, blogID, userID int64) (*model.BlogLikeResponse, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	var resp model.BlogLikeResponse
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.blogs WHERE blog_id = @p1`, blogID).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrNotFound
		}

		var likedCount int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM dbo.blog_likes WITH (UPDLOCK, HOLDLOCK)
			WHERE blog_id = @p1 AND user_id = @p2
		`, blogID, userID).Scan(&likedCount); err != nil {
			return err
		}

		liked := false
		if likedCount > 0 {
			if _, err := tx.ExecContext(ctx, `
				DELETE FROM dbo.blog_likes WHERE blog_id = @p1 AND user_id = @p2
			`, blogID, userID); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO dbo.blog_likes (blog_id, user_id) VALUES (@p1, @p2)
			`, blogID, userID); err != nil {
				return err
			}
			liked = true
		}

		var total int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM dbo.blog_likes WHERE blog_id = @p1
		`, blogID).Scan(&total); err != nil {
			return err
		}

		resp = model.BlogLikeResponse{
			BlogID:     blogID,
			LikesCount: total,
			Liked:      liked,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ToggleCommentLike toggles a user's like on a blog comment atomically and prevents duplicate likes.
func (r *BlogRepository) ToggleCommentLike(ctx context.Context, blogID, commentID, userID int64) (*model.CommentLikeResponse, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	var resp model.CommentLikeResponse
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM dbo.blog_comments WHERE comment_id = @p1 AND blog_id = @p2
		`, commentID, blogID).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrNotFound
		}

		var likedCount int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM dbo.blog_comment_likes WITH (UPDLOCK, HOLDLOCK)
			WHERE comment_id = @p1 AND user_id = @p2
		`, commentID, userID).Scan(&likedCount); err != nil {
			return err
		}

		liked := false
		if likedCount > 0 {
			if _, err := tx.ExecContext(ctx, `
				DELETE FROM dbo.blog_comment_likes WHERE comment_id = @p1 AND user_id = @p2
			`, commentID, userID); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO dbo.blog_comment_likes (comment_id, user_id) VALUES (@p1, @p2)
			`, commentID, userID); err != nil {
				return err
			}
			liked = true
		}

		var total int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM dbo.blog_comment_likes WHERE comment_id = @p1
		`, commentID).Scan(&total); err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE dbo.blog_comments
			SET upvotes_count = @p2, updated_at = SYSDATETIMEOFFSET()
			WHERE comment_id = @p1
		`, commentID, total); err != nil {
			return err
		}

		resp = model.CommentLikeResponse{
			CommentID:    commentID,
			BlogID:       blogID,
			UpvotesCount: total,
			Liked:        liked,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetEditorialByProblem retrieves the editorial associated with a problem ID or code.
func (r *BlogRepository) GetEditorialByProblem(ctx context.Context, problemIDOrCode string, includeUnpublished bool) (*model.ProblemEditorial, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	pid, err := resolveProblemID(ctx, r.db, strings.TrimSpace(problemIDOrCode))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var ed model.ProblemEditorial
	var timeComp, spaceComp sql.NullString
	var createdAt, updatedAt time.Time

	err = r.db.QueryRowContext(ctx, `
		SELECT
			pe.editorial_id,
			pe.problem_id,
			p.problem_code,
			p.title AS problem_title,
			pe.author_id,
			u.username AS author,
			u.rating AS author_rating,
			pe.title,
			pe.content,
			pe.time_complexity,
			pe.space_complexity,
			pe.is_published,
			pe.created_at,
			pe.updated_at
		FROM dbo.problem_editorials pe
		INNER JOIN dbo.problems p ON p.problem_id = pe.problem_id
		INNER JOIN dbo.users u ON u.user_id = pe.author_id
		WHERE pe.problem_id = @p1
		  AND (@p2 = 1 OR pe.is_published = 1)
	`, pid, boolToInt(includeUnpublished)).Scan(
		&ed.EditorialID, &ed.ProblemID, &ed.ProblemCode, &ed.ProblemTitle,
		&ed.AuthorID, &ed.Author, &ed.AuthorRating,
		&ed.Title, &ed.Content, &timeComp, &spaceComp,
		&ed.IsPublished, &createdAt, &updatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	ed.TimeComplexity = nullStrToPtr(timeComp)
	ed.SpaceComplexity = nullStrToPtr(spaceComp)
	ed.CreatedAt = formatTimeISO(createdAt)
	ed.UpdatedAt = formatTimeISO(updatedAt)
	return &ed, nil
}

// UpsertEditorial creates or updates the editorial for an existing problem.
func (r *BlogRepository) UpsertEditorial(ctx context.Context, problemIDOrCode string, authorID int64, req model.UpsertEditorialRequest) (*model.ProblemEditorial, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	pid, err := resolveProblemID(ctx, r.db, strings.TrimSpace(problemIDOrCode))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	isPublished := true
	if req.IsPublished != nil {
		isPublished = *req.IsPublished
	}

	var timeComp, spaceComp *string
	if req.TimeComplexity != nil {
		v := strings.TrimSpace(*req.TimeComplexity)
		if v != "" {
			timeComp = &v
		}
	}
	if req.SpaceComplexity != nil {
		v := strings.TrimSpace(*req.SpaceComplexity)
		if v != "" {
			spaceComp = &v
		}
	}

	err = WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM dbo.problem_editorials WITH (UPDLOCK, HOLDLOCK)
			WHERE problem_id = @p1
		`, pid).Scan(&exists); err != nil {
			return err
		}

		if exists == 0 {
			_, err = tx.ExecContext(ctx, `
				INSERT INTO dbo.problem_editorials (
					problem_id, author_id, title, content, time_complexity, space_complexity, is_published
				) VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7)
			`, pid, authorID, strings.TrimSpace(req.Title), strings.TrimSpace(req.Content),
				timeComp, spaceComp, isPublished,
			)
			return err
		}

		_, err = tx.ExecContext(ctx, `
			UPDATE dbo.problem_editorials
			SET author_id        = @p2,
			    title            = @p3,
			    content          = @p4,
			    time_complexity  = @p5,
			    space_complexity = @p6,
			    is_published     = @p7,
			    updated_at       = SYSDATETIMEOFFSET()
			WHERE problem_id = @p1
		`, pid, authorID, strings.TrimSpace(req.Title), strings.TrimSpace(req.Content),
			timeComp, spaceComp, isPublished,
		)
		return err
	})
	if err != nil {
		return nil, err
	}

	return r.GetEditorialByProblem(ctx, problemIDOrCode, true)
}

// DeleteEditorial removes the editorial associated with an existing problem.
func (r *BlogRepository) DeleteEditorial(ctx context.Context, problemIDOrCode string) error {
	if r == nil || r.db == nil {
		return ErrNilDB
	}

	pid, err := resolveProblemID(ctx, r.db, strings.TrimSpace(problemIDOrCode))
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return err
	}

	res, err := r.db.ExecContext(ctx, `DELETE FROM dbo.problem_editorials WHERE problem_id = @p1`, pid)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

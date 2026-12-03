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

func (r *BlogRepository) loadBlogTagsMap(ctx context.Context) (map[int64][]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT bt.blog_id, t.tag_name
		FROM dbo.blog_tags bt
		INNER JOIN dbo.tags t ON t.tag_id = bt.tag_id
		ORDER BY t.tag_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	m := make(map[int64][]string)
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

func (r *BlogRepository) GetBlogs(ctx context.Context, statusFilter string) ([]model.Blog, error) {
	query := `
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
			ISNULL((SELECT COUNT(*) FROM dbo.blog_comments bc WHERE bc.blog_id = b.blog_id), 0) AS comments_count
		FROM dbo.blogs b
		INNER JOIN dbo.users u ON u.user_id = b.author_id
		LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		WHERE (@p1 = '' OR b.status = @p1)
		ORDER BY ISNULL(b.published_at, b.created_at) DESC, b.blog_id DESC;
	`

	rows, err := r.db.QueryContext(ctx, query, strings.TrimSpace(statusFilter))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tagMap, err := r.loadBlogTagsMap(ctx)
	if err != nil {
		return nil, err
	}

	blogs := make([]model.Blog, 0)
	for rows.Next() {
		var b model.Blog
		var avatar, summary sql.NullString
		var contestID sql.NullInt64
		var pubAt sql.NullTime
		var createdAt time.Time

		if err := rows.Scan(
			&b.BlogID, &b.AuthorID, &b.Author, &b.AuthorRating, &avatar,
			&contestID, &b.Title, &b.Category, &summary, &b.Content, &b.Status,
			&pubAt, &createdAt, &b.CommentsCount,
		); err != nil {
			return nil, err
		}

		b.AuthorAvatar = nullStrToPtr(avatar)
		b.ContestID = nullInt64ToPtr(contestID)
		b.Summary = nullStrToPtr(summary)
		b.PublishedAt = nullTimeToPtr(pubAt)
		b.CreatedAt = formatTimeISO(createdAt)
		b.Tags = tagMap[b.BlogID]
		if b.Tags == nil {
			b.Tags = []string{}
		}
		blogs = append(blogs, b)
	}
	return blogs, rows.Err()
}

func (r *BlogRepository) GetBlogByID(ctx context.Context, blogID int64) (*model.Blog, error) {
	all, err := r.GetBlogs(ctx, "")
	if err != nil {
		return nil, err
	}
	var target *model.Blog
	for i := range all {
		if all[i].BlogID == blogID {
			target = &all[i]
			break
		}
	}
	if target == nil {
		return nil, sql.ErrNoRows
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT bc.comment_id, bc.blog_id, bc.user_id, u.username, u.rating,
		       up.avatar_url, bc.content, bc.upvotes_count, bc.created_at
		FROM dbo.blog_comments bc
		INNER JOIN dbo.users u ON u.user_id = bc.user_id
		LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		WHERE bc.blog_id = @p1
		ORDER BY bc.created_at DESC
	`, blogID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	target.Comments = []model.BlogComment{}
	for rows.Next() {
		var c model.BlogComment
		var avatar sql.NullString
		var createdAt time.Time
		if err := rows.Scan(&c.CommentID, &c.BlogID, &c.UserID, &c.Author, &c.AuthorRating, &avatar, &c.Content, &c.UpvotesCount, &createdAt); err != nil {
			return nil, err
		}
		c.AuthorAvatar = nullStrToPtr(avatar)
		c.CreatedAt = formatTimeISO(createdAt)
		target.Comments = append(target.Comments, c)
	}
	return target, rows.Err()
}

func (r *BlogRepository) CreateBlog(ctx context.Context, req model.CreateBlogRequest) (*model.Blog, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	authorID, err := resolveUserID(ctx, tx, req.AuthorUsername)
	if err != nil {
		return nil, fmt.Errorf("author not found: %w", err)
	}

	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "pending"
	}
	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "Editorials"
	}

	var publishedAt *time.Time
	if status == "approved" {
		now := time.Now().UTC()
		publishedAt = &now
	}

	var blogID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO dbo.blogs (author_id, contest_id, title, category, summary, content, status, published_at)
		OUTPUT INSERTED.blog_id
		VALUES (@p1, @p2, @p3, @p4, NULLIF(@p5, ''), @p6, @p7, @p8)
	`, authorID, req.ContestID, req.Title, category, req.Summary, req.Content, status, publishedAt).Scan(&blogID)
	if err != nil {
		return nil, err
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
		if _, err := tx.ExecContext(ctx, `INSERT INTO dbo.blog_tags (blog_id, tag_id) VALUES (@p1, @p2)`, blogID, tagID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetBlogByID(ctx, blogID)
}

func (r *BlogRepository) UpdateBlogStatus(ctx context.Context, blogID int64, status string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE dbo.blogs
		SET status = @p2,
		    published_at = CASE WHEN @p2 = 'approved' AND published_at IS NULL THEN SYSDATETIMEOFFSET() ELSE published_at END,
		    updated_at = SYSDATETIMEOFFSET()
		WHERE blog_id = @p1
	`, blogID, status)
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

func (r *BlogRepository) AddComment(ctx context.Context, blogID int64, req model.CreateCommentRequest) (*model.BlogComment, error) {
	userID, err := resolveUserID(ctx, r.db, req.Username)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	var commentID int64
	err = r.db.QueryRowContext(ctx, `
		INSERT INTO dbo.blog_comments (blog_id, user_id, content)
		OUTPUT INSERTED.comment_id
		VALUES (@p1, @p2, @p3)
	`, blogID, userID, req.Content).Scan(&commentID)
	if err != nil {
		return nil, err
	}

	var c model.BlogComment
	var avatar sql.NullString
	var createdAt time.Time
	err = r.db.QueryRowContext(ctx, `
		SELECT bc.comment_id, bc.blog_id, bc.user_id, u.username, u.rating,
		       up.avatar_url, bc.content, bc.upvotes_count, bc.created_at
		FROM dbo.blog_comments bc
		INNER JOIN dbo.users u ON u.user_id = bc.user_id
		LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		WHERE bc.comment_id = @p1
	`, commentID).Scan(&c.CommentID, &c.BlogID, &c.UserID, &c.Author, &c.AuthorRating, &avatar, &c.Content, &c.UpvotesCount, &createdAt)
	if err != nil {
		return nil, err
	}
	c.AuthorAvatar = nullStrToPtr(avatar)
	c.CreatedAt = formatTimeISO(createdAt)
	return &c, nil
}

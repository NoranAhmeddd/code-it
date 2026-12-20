package model

type BlogComment struct {
	CommentID    int64   `json:"comment_id"`
	BlogID       int64   `json:"blog_id"`
	UserID       int64   `json:"user_id"`
	Author       string  `json:"author"`
	AuthorRating int     `json:"author_rating"`
	AuthorAvatar *string `json:"author_avatar"`
	Content      string  `json:"content"`
	UpvotesCount int     `json:"upvotes_count"`
	LikedByMe    bool    `json:"liked_by_me"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at,omitempty"`
}

type Blog struct {
	BlogID        int64         `json:"blog_id"`
	AuthorID      int64         `json:"author_id"`
	Author        string        `json:"author"`
	AuthorRating  int           `json:"author_rating"`
	AuthorAvatar  *string       `json:"author_avatar"`
	ContestID     *int64        `json:"contest_id,omitempty"`
	Title         string        `json:"title"`
	Category      string        `json:"category"`
	Summary       *string       `json:"summary"`
	Content       string        `json:"content"`
	Status        string        `json:"status"`
	PublishedAt   *string       `json:"published_at,omitempty"`
	CreatedAt     string        `json:"created_at"`
	UpdatedAt     string        `json:"updated_at,omitempty"`
	Tags          []string      `json:"tags"`
	LikesCount    int           `json:"likes_count"`
	LikedByMe     bool          `json:"liked_by_me"`
	CommentsCount int           `json:"comments_count"`
	Comments      []BlogComment `json:"comments,omitempty"`
}

type BlogQueryParams struct {
	Page         int
	Limit        int
	Category     string
	Status       string
	Search       string
	Author       string
	ViewerUserID int64
}

type BlogLikeResponse struct {
	BlogID     int64 `json:"blog_id"`
	LikesCount int   `json:"likes_count"`
	Liked      bool  `json:"liked"`
}

type CommentLikeResponse struct {
	CommentID    int64 `json:"comment_id"`
	BlogID       int64 `json:"blog_id"`
	UpvotesCount int   `json:"upvotes_count"`
	Liked        bool  `json:"liked"`
}

type PaginatedBlogsResponse struct {
	Items      []Blog         `json:"items"`
	Pagination PaginationMeta `json:"pagination"`
}

type PaginatedCommentsResponse struct {
	Items      []BlogComment  `json:"items"`
	Pagination PaginationMeta `json:"pagination"`
}

type CreateBlogRequest struct {
	ContestID *int64   `json:"contest_id,omitempty"`
	Title     string   `json:"title"`
	Category  string   `json:"category"`
	Summary   string   `json:"summary"`
	Content   string   `json:"content"`
	Tags      []string `json:"tags"`
	Status    string   `json:"status,omitempty"`
}

type UpdateBlogRequest struct {
	ContestID *int64   `json:"contest_id,omitempty"`
	Title     *string  `json:"title,omitempty"`
	Category  *string  `json:"category,omitempty"`
	Summary   *string  `json:"summary,omitempty"`
	Content   *string  `json:"content,omitempty"`
	Tags      []string `json:"tags,omitempty"`
	HasTags   bool     `json:"-"`
	Status    *string  `json:"status,omitempty"`
}

type CreateCommentRequest struct {
	Content string `json:"content"`
}

type ProblemEditorial struct {
	EditorialID     int64   `json:"editorial_id"`
	ProblemID       int64   `json:"problem_id"`
	ProblemCode     string  `json:"problem_code"`
	ProblemTitle    string  `json:"problem_title"`
	AuthorID        int64   `json:"author_id"`
	Author          string  `json:"author"`
	AuthorRating    int     `json:"author_rating"`
	Title           string  `json:"title"`
	Content         string  `json:"content"`
	TimeComplexity  *string `json:"time_complexity,omitempty"`
	SpaceComplexity *string `json:"space_complexity,omitempty"`
	IsPublished     bool    `json:"is_published"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

type UpsertEditorialRequest struct {
	Title           string  `json:"title"`
	Content         string  `json:"content"`
	TimeComplexity  *string `json:"time_complexity,omitempty"`
	SpaceComplexity *string `json:"space_complexity,omitempty"`
	IsPublished     *bool   `json:"is_published,omitempty"`
}

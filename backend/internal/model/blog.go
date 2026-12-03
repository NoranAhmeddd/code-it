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
	CreatedAt    string  `json:"created_at"`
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
	Tags          []string      `json:"tags"`
	CommentsCount int           `json:"comments_count"`
	Comments      []BlogComment `json:"comments,omitempty"`
}

type CreateBlogRequest struct {
	AuthorUsername string   `json:"author"`
	ContestID      *int64   `json:"contest_id,omitempty"`
	Title          string   `json:"title"`
	Category       string   `json:"category"`
	Summary        string   `json:"summary"`
	Content        string   `json:"content"`
	Tags           []string `json:"tags"`
	Status         string   `json:"status"`
}

type CreateCommentRequest struct {
	Username string `json:"username"`
	Content  string `json:"content"`
}

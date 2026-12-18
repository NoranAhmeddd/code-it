package model

// CreateBookmarkRequest represents the JSON body for POST /api/bookmarks.
type CreateBookmarkRequest struct {
	ProblemID   *int64 `json:"problem_id,omitempty"`
	ProblemCode string `json:"problem_code,omitempty"`
}

// BookmarkItem represents a bookmarked problem with summary metadata.
type BookmarkItem struct {
	ProblemID        int64    `json:"problem_id"`
	ProblemCode      string   `json:"problem_code"`
	Slug             string   `json:"slug"`
	Title            string   `json:"title"`
	DifficultyRating *int64   `json:"difficulty_rating,omitempty"`
	TargetDivision   *string  `json:"target_division,omitempty"`
	Status           string   `json:"status"`
	Tags             []string `json:"tags"`
	BookmarkedAt     string   `json:"bookmarked_at"`
}

// BookmarkStatusResponse reports whether a user has bookmarked a specific problem.
type BookmarkStatusResponse struct {
	ProblemID    int64   `json:"problem_id"`
	ProblemCode  string  `json:"problem_code"`
	Bookmarked   bool    `json:"bookmarked"`
	BookmarkedAt *string `json:"bookmarked_at,omitempty"`
}

// PaginatedBookmarksResponse wraps paginated bookmarked problems.
type PaginatedBookmarksResponse struct {
	Items      []BookmarkItem `json:"items"`
	Pagination PaginationMeta `json:"pagination"`
}

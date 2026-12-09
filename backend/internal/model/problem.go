package model

type ProblemExample struct {
	ExampleID      int64   `json:"example_id"`
	InputData      string  `json:"input_data"`
	ExpectedOutput string  `json:"expected_output"`
	Explanation    *string `json:"explanation,omitempty"`
	DisplayOrder   int     `json:"display_order"`
}

type Problem struct {
	ProblemID        int64            `json:"problem_id"`
	ProblemCode      *string          `json:"problem_code"`
	Slug             *string          `json:"slug"`
	Title            *string          `json:"title"`
	Statement        *string          `json:"statement,omitempty"`
	InputFormat      *string          `json:"input_format,omitempty"`
	OutputFormat     *string          `json:"output_format,omitempty"`
	Constraints      *string          `json:"constraints,omitempty"`
	DifficultyRating *int64           `json:"difficulty_rating"`
	TargetDivision   *string          `json:"target_division"`
	TimeLimitMS      *int64           `json:"time_limit_ms"`
	MemoryLimitMB    *int64           `json:"memory_limit_mb"`
	Status           *string          `json:"status"`
	Author           *string          `json:"author,omitempty"`
	AuthorRating     *int             `json:"author_rating,omitempty"`
	CreatedAt        *string          `json:"created_at,omitempty"`
	Tags             []string         `json:"tags"`
	Examples         []ProblemExample `json:"examples,omitempty"`
	SubmissionsCount int              `json:"submissions_count"`
	AcceptedCount    int              `json:"accepted_count"`
	UserStatus       *string          `json:"user_status,omitempty"`
}

type PaginationMeta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type ProblemQueryParams struct {
	Page       int
	Limit      int
	Search     string
	Difficulty string
	MinRating  *int
	MaxRating  *int
	Tags       []string
	Division   string
	Status     string
	UserStatus string
	Username   string
	Sort       string
	Order      string
}

type PaginatedProblemsResponse struct {
	Items      []Problem      `json:"items"`
	Pagination PaginationMeta `json:"pagination"`
}

type CreateProblemRequest struct {
	ProblemCode      string   `json:"problem_code"`
	Title            string   `json:"title"`
	Statement        string   `json:"statement"`
	InputFormat      string   `json:"input_format"`
	OutputFormat     string   `json:"output_format"`
	Constraints      string   `json:"constraints"`
	DifficultyRating int      `json:"difficulty_rating"`
	TargetDivision   string   `json:"target_division"`
	TimeLimitMS      int      `json:"time_limit_ms"`
	MemoryLimitMB    int      `json:"memory_limit_mb"`
	Tags             []string `json:"tags"`
	SampleInput      string   `json:"sample_input"`
	SampleOutput     string   `json:"sample_output"`
	AuthorUsername   string   `json:"author"`
	Status           string   `json:"status"`
}

type UpdateStatusRequest struct {
	Status string `json:"status"`
}

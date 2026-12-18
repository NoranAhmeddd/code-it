package model

// ProblemExampleInput represents a sample input/output pair in a contribution submission.
type ProblemExampleInput struct {
	InputData      string  `json:"input_data"`
	ExpectedOutput string  `json:"expected_output"`
	Explanation    *string `json:"explanation,omitempty"`
}

// ProblemContributionRequest represents the payload to submit a community problem contribution.
type ProblemContributionRequest struct {
	ProblemCode      string                `json:"problem_code"`
	Title            string                `json:"title"`
	Statement        string                `json:"statement"`
	InputFormat      string                `json:"input_format"`
	OutputFormat     string                `json:"output_format"`
	Constraints      string                `json:"constraints"`
	DifficultyRating *int                  `json:"difficulty_rating"`
	TargetDivision   string                `json:"target_division"`
	TimeLimitMS      int                   `json:"time_limit_ms"`
	MemoryLimitMB    int                   `json:"memory_limit_mb"`
	Tags             []string              `json:"tags"`
	SampleInput      string                `json:"sample_input"`
	SampleOutput     string                `json:"sample_output"`
	Examples         []ProblemExampleInput `json:"examples"`
}

// ReviewContributionRequest represents an admin review decision for a pending contribution.
type ReviewContributionRequest struct {
	Decision string `json:"decision"`
	Status   string `json:"status"`
	Notes    string `json:"notes,omitempty"`
}

// ContributionQueryParams filters and paginates problem contribution listings.
type ContributionQueryParams struct {
	Page   int
	Limit  int
	Status string
	Author string
	Search string
}

// ProblemContribution represents a community-contributed problem and its review status.
type ProblemContribution struct {
	ProblemID        int64            `json:"problem_id"`
	ProblemCode      string           `json:"problem_code"`
	Slug             string           `json:"slug"`
	Title            string           `json:"title"`
	Statement        string           `json:"statement"`
	InputFormat      *string          `json:"input_format,omitempty"`
	OutputFormat     *string          `json:"output_format,omitempty"`
	Constraints      *string          `json:"constraints,omitempty"`
	DifficultyRating *int64           `json:"difficulty_rating,omitempty"`
	TargetDivision   *string          `json:"target_division,omitempty"`
	TimeLimitMS      int64            `json:"time_limit_ms"`
	MemoryLimitMB    int64            `json:"memory_limit_mb"`
	Status           string           `json:"status"`
	Author           string           `json:"author"`
	AuthorRating     *int             `json:"author_rating,omitempty"`
	Tags             []string         `json:"tags"`
	Examples         []ProblemExample `json:"examples,omitempty"`
	CreatedAt        string           `json:"created_at"`
	UpdatedAt        string           `json:"updated_at"`
}

// PaginatedContributionsResponse wraps paginated problem contributions.
type PaginatedContributionsResponse struct {
	Items      []ProblemContribution `json:"items"`
	Pagination PaginationMeta        `json:"pagination"`
}

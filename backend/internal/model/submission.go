package model

type ProgrammingLanguage struct {
	LanguageID      int     `json:"language_id"`
	LanguageName    string  `json:"language_name"`
	LanguageVersion string  `json:"language_version"`
	CompilerCommand *string `json:"compiler_command,omitempty"`
	IsEnabled       bool    `json:"is_enabled"`
}

type Submission struct {
	SubmissionID    int64                  `json:"submission_id"`
	UserID          int64                  `json:"user_id"`
	Username        string                 `json:"username"`
	ProblemID       int64                  `json:"problem_id"`
	ProblemCode     string                 `json:"problem_code"`
	ProblemTitle    string                 `json:"problem_title"`
	ContestID       *int64                 `json:"contest_id,omitempty"`
	ContestCode     *string                `json:"contest_code,omitempty"`
	LanguageID      int                    `json:"language_id"`
	Language        string                 `json:"language"`
	SourceCode      string                 `json:"source_code"`
	Verdict         string                 `json:"verdict"`
	ExecutionTimeMS *int                   `json:"execution_time_ms"`
	MemoryUsedKB    *int64                 `json:"memory_used_kb"`
	PassedTestCases int                    `json:"passed_test_cases"`
	TotalTestCases  int                    `json:"total_test_cases"`
	SubmittedAt     string                 `json:"submitted_at"`
	JudgedAt        *string                `json:"judged_at,omitempty"`
	TestResults     []SubmissionTestResult `json:"test_results,omitempty"`
}

type SubmissionTestResult struct {
	ResultID        int64   `json:"result_id"`
	TestCaseID      int64   `json:"test_case_id"`
	Verdict         string  `json:"verdict"`
	ExecutionTimeMS *int    `json:"execution_time_ms,omitempty"`
	MemoryUsedKB    *int64  `json:"memory_used_kb,omitempty"`
	ActualOutput    *string `json:"actual_output,omitempty"`
	ExpectedOutput  *string `json:"expected_output,omitempty"`
}

type CreateSubmissionRequest struct {
	Username    string  `json:"username"`
	ProblemID   *int64  `json:"problem_id,omitempty"`
	ProblemCode string  `json:"problem_code"`
	ContestCode *string `json:"contest_code,omitempty"`
	Language    string  `json:"language"`
	SourceCode  string  `json:"source_code"`
}

type SubmissionQueryParams struct {
	Username string
	Problem  string
	Contest  string
	Language string
	Verdict  string
	Page     int
	Limit    int
}

type PaginatedSubmissionsResponse struct {
	Items      []Submission   `json:"items"`
	Pagination PaginationMeta `json:"pagination"`
}

type JudgeSubmissionRequest struct {
	Verdict         string  `json:"verdict"`
	ExecutionTimeMS *int    `json:"execution_time_ms,omitempty"`
	MemoryUsedKB    *int64  `json:"memory_used_kb,omitempty"`
	PassedTestCases int     `json:"passed_test_cases"`
	TotalTestCases  int     `json:"total_test_cases"`
	JudgedAt        *string `json:"judged_at,omitempty"`
}

type JudgeSubmissionResponse struct {
	Submission *Submission               `json:"submission"`
	Standings  *ContestStandingsResponse `json:"standings,omitempty"`
}

type SubmissionTestCase struct {
	TestCaseID     int64  `json:"test_case_id"`
	InputData      string `json:"input_data"`
	ExpectedOutput string `json:"expected_output"`
	DisplayOrder   int    `json:"display_order"`
}

type QueuedSubmissionJob struct {
	SubmissionID  int64                `json:"submission_id"`
	ProblemID     int64                `json:"problem_id"`
	ContestID     *int64               `json:"contest_id,omitempty"`
	Language      string               `json:"language"`
	SourceCode    string               `json:"source_code"`
	TimeLimitMS   int                  `json:"time_limit_ms"`
	MemoryLimitMB int                  `json:"memory_limit_mb"`
	TestCases     []SubmissionTestCase `json:"test_cases"`
}

type SubmissionTestResultInput struct {
	TestCaseID      int64   `json:"test_case_id"`
	Verdict         string  `json:"verdict"`
	ExecutionTimeMS *int    `json:"execution_time_ms,omitempty"`
	MemoryUsedKB    *int64  `json:"memory_used_kb,omitempty"`
	ErrorMessage    *string `json:"error_message,omitempty"`
}

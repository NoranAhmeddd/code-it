package model

type ProgrammingLanguage struct {
	LanguageID      int     `json:"language_id"`
	LanguageName    string  `json:"language_name"`
	LanguageVersion string  `json:"language_version"`
	CompilerCommand *string `json:"compiler_command,omitempty"`
	IsEnabled       bool    `json:"is_enabled"`
}

type Submission struct {
	SubmissionID    int64   `json:"submission_id"`
	UserID          int64   `json:"user_id"`
	Username        string  `json:"username"`
	ProblemID       int64   `json:"problem_id"`
	ProblemCode     string  `json:"problem_code"`
	ProblemTitle    string  `json:"problem_title"`
	ContestID       *int64  `json:"contest_id,omitempty"`
	ContestCode     *string `json:"contest_code,omitempty"`
	LanguageID      int     `json:"language_id"`
	Language        string  `json:"language"`
	SourceCode      string  `json:"source_code"`
	Verdict         string  `json:"verdict"`
	ExecutionTimeMS *int    `json:"execution_time_ms"`
	MemoryUsedKB    *int64  `json:"memory_used_kb"`
	PassedTestCases int     `json:"passed_test_cases"`
	TotalTestCases  int     `json:"total_test_cases"`
	SubmittedAt     string  `json:"submitted_at"`
	JudgedAt        *string `json:"judged_at,omitempty"`
}

type CreateSubmissionRequest struct {
	Username    string  `json:"username"`
	ProblemCode string  `json:"problem_code"`
	ContestCode *string `json:"contest_code,omitempty"`
	Language    string  `json:"language"`
	SourceCode  string  `json:"source_code"`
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

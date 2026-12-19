package model

type Contest struct {
	ContestID        int64    `json:"contest_id"`
	ContestCode      string   `json:"contest_code"`
	ContestName      string   `json:"contest_name"`
	Description      *string  `json:"description"`
	ContestType      string   `json:"contest_type"`
	StartTime        string   `json:"start_time"`
	EndTime          string   `json:"end_time"`
	DurationMinutes  int      `json:"duration_minutes"`
	IsRated          bool     `json:"is_rated"`
	ScoringType      string   `json:"scoring_type"`
	ReviewStatus     string   `json:"review_status"`
	Status           string   `json:"status"`
	Author           string   `json:"author"`
	AuthorRating     int      `json:"author_rating"`
	CreatedAt        string   `json:"created_at"`
	ParticipantCount int      `json:"participant_count"`
	Problems         []string `json:"problems"`
	Registered       bool     `json:"registered"`
	YourRank         *int     `json:"your_rank,omitempty"`
	RatingChange     *int     `json:"rating_change,omitempty"`
}

type ContestProblemItem struct {
	ProblemID     int64  `json:"problem_id"`
	ProblemCode   string `json:"problem_code"`
	Label         string `json:"label"`
	Title         string `json:"title"`
	DisplayOrder  int    `json:"display_order"`
	MaxScore      *int   `json:"max_score"`
	TimeLimitMS   int    `json:"time_limit_ms"`
	MemoryLimitMB int    `json:"memory_limit_mb"`
	SolvedCount   int    `json:"solved_count"`
}

type ContestStandingProblemResult struct {
	Attempts      int    `json:"attempts"`
	WrongAttempts int    `json:"wrong_attempts"`
	Score         int    `json:"score"`
	Time          string `json:"time"`
	Penalty       int    `json:"penalty"`
	Verdict       string `json:"verdict"`
	Solved        bool   `json:"solved"`
}

type ContestStandingRow struct {
	Rank           int                                     `json:"rank"`
	UserID         int64                                   `json:"user_id"`
	Username       string                                  `json:"username"`
	CountryCode    *string                                 `json:"country_code"`
	Rating         int                                     `json:"rating"`
	Solved         int                                     `json:"solved"`
	Penalty        int                                     `json:"penalty"`
	TotalScore     int                                     `json:"total_score"`
	ProblemResults map[string]ContestStandingProblemResult `json:"problem_results"`
}

type ContestDetailResponse struct {
	Contest     Contest              `json:"contest"`
	Problems    []ContestProblemItem `json:"problems"`
	Standings   []ContestStandingRow `json:"standings"`
	Submissions []Submission         `json:"submissions"`
}

type CreateContestRequest struct {
	ContestCode     string   `json:"contest_code"`
	ContestName     string   `json:"contest_name"`
	Description     string   `json:"description"`
	ContestType     string   `json:"contest_type"`
	StartTime       string   `json:"start_time"`
	DurationMinutes int      `json:"duration_minutes"`
	IsRated         *bool    `json:"is_rated"`
	ScoringType     string   `json:"scoring_type"`
	Problems        []string `json:"problems"`
	AuthorUsername  string   `json:"author"`
	ReviewStatus    string   `json:"review_status"`
	Status          string   `json:"status"`
}

type RegisterContestRequest struct {
	Username string `json:"username"`
}

type ContestStandingsResponse struct {
	ContestID   int64                `json:"contest_id"`
	ContestCode string               `json:"contest_code"`
	ContestName string               `json:"contest_name"`
	ScoringType string               `json:"scoring_type"`
	Sequence    int64                `json:"sequence"`
	UpdatedAt   string               `json:"updated_at"`
	Standings   []ContestStandingRow `json:"standings"`
}

type ContestParticipant struct {
	UserID       int64  `json:"user_id"`
	Username     string `json:"username"`
	Rating       int    `json:"rating"`
	RegisteredAt string `json:"registered_at"`
}

type StandingsBroadcastMessage struct {
	Type                    string               `json:"type"`
	ContestID               int64                `json:"contest_id"`
	ContestCode             string               `json:"contest_code"`
	ScoringType             string               `json:"scoring_type"`
	Sequence                int64                `json:"sequence"`
	TriggeredBySubmissionID *int64               `json:"triggered_by_submission_id,omitempty"`
	UpdatedAt               string               `json:"updated_at"`
	Standings               []ContestStandingRow `json:"standings"`
}

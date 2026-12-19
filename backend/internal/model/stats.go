package model

// VerdictStat represents submission count and share for a single judge verdict.
type VerdictStat struct {
	Verdict    string  `json:"verdict"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

// LanguageStat represents submission count for a programming language.
type LanguageStat struct {
	Language string `json:"language"`
	Count    int    `json:"count"`
}

// TagStat represents solved problem count for a problem tag.
type TagStat struct {
	Tag         string `json:"tag"`
	SolvedCount int    `json:"solved_count"`
}

// UserStatsResponse provides aggregated user statistics for profiles and dashboards.
type UserStatsResponse struct {
	UserID               int64                      `json:"user_id"`
	Username             string                     `json:"username"`
	Rating               int                        `json:"rating"`
	MaxRating            int                        `json:"max_rating"`
	RankTitle            string                     `json:"rank_title"`
	GlobalRank           int                        `json:"global_rank"`
	TotalSubmissions     int                        `json:"total_submissions"`
	AcceptedSubmissions  int                        `json:"accepted_submissions"`
	AcceptanceRate       float64                    `json:"acceptance_rate"`
	ProblemsSolved       int                        `json:"problems_solved"`
	ProblemsAttempted    int                        `json:"problems_attempted"`
	ContestsParticipated int                        `json:"contests_participated"`
	ActiveDays           int                        `json:"active_days"`
	CurrentStreak        int                        `json:"current_streak"`
	MaxStreak            int                        `json:"max_streak"`
	VerdictStats         []VerdictStat              `json:"verdict_stats"`
	LanguageStats        []LanguageStat             `json:"language_stats"`
	SolvedByRating       []RatingDistributionBucket `json:"solved_by_rating"`
	SolvedByTag          []TagStat                  `json:"solved_by_tag"`
	DailyActivity        []DailyActivityItem        `json:"daily_activity"`
}

// UserActivityResponse provides a user's daily activity history, streaks, and recent submissions.
type UserActivityResponse struct {
	UserID              int64               `json:"user_id"`
	Username            string              `json:"username"`
	Days                int                 `json:"days"`
	TotalSubmissions    int                 `json:"total_submissions"`
	AcceptedSubmissions int                 `json:"accepted_submissions"`
	ProblemsSolved      int                 `json:"problems_solved"`
	ActiveDays          int                 `json:"active_days"`
	CurrentStreak       int                 `json:"current_streak"`
	MaxStreak           int                 `json:"max_streak"`
	DailyActivity       []DailyActivityItem `json:"daily_activity"`
	RecentSubmissions   []Submission        `json:"recent_submissions"`
}

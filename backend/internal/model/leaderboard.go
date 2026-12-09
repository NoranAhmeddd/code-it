package model

type LeaderboardQueryParams struct {
	Page            int
	Limit           int
	Search          string
	Country         string
	MinRating       *int
	MaxRating       *int
	RankTier        string
	Sort            string
	Order           string
	IncludeInactive bool
}

type LeaderboardUser struct {
	UserID               int64   `json:"user_id"`
	Username             string  `json:"username"`
	DisplayName          *string `json:"display_name"`
	Role                 string  `json:"role"`
	IsActive             bool    `json:"is_active"`
	Rating               int     `json:"rating"`
	MaxRating            int     `json:"max_rating"`
	RankTitle            string  `json:"rank_title"`
	LastRatingChange     *int    `json:"last_rating_change"`
	LastRatedAt          *string `json:"last_rated_at,omitempty"`
	ContributionScore    int     `json:"contribution_score"`
	AvatarURL            *string `json:"avatar_url"`
	CountryCode          *string `json:"country_code"`
	University           *string `json:"university"`
	GlobalRank           int     `json:"global_rank"`
	ProblemsSolved       int     `json:"problems_solved"`
	ContestsParticipated int     `json:"contests_participated"`
}

type PaginatedLeaderboardResponse struct {
	Items      []LeaderboardUser `json:"items"`
	Pagination PaginationMeta    `json:"pagination"`
}

type UserRatingInfoResponse struct {
	UserID               int64               `json:"user_id"`
	Username             string              `json:"username"`
	DisplayName          *string             `json:"display_name"`
	CountryCode          *string             `json:"country_code"`
	Rating               int                 `json:"rating"`
	MaxRating            int                 `json:"max_rating"`
	RankTitle            string              `json:"rank_title"`
	MaxRankTitle         string              `json:"max_rank_title"`
	GlobalRank           int                 `json:"global_rank"`
	LastRatingChange     *int                `json:"last_rating_change"`
	ContestsParticipated int                 `json:"contests_participated"`
	RatingHistory        []RatingHistoryItem `json:"rating_history"`
}

package model

type UserSummary struct {
	UserID               int64   `json:"user_id"`
	Username             string  `json:"username"`
	DisplayName          *string `json:"display_name"`
	Email                string  `json:"email"`
	Role                 string  `json:"role"`
	IsActive             bool    `json:"is_active"`
	Rating               int     `json:"rating"`
	MaxRating            int     `json:"max_rating"`
	ContributionScore    int     `json:"contribution_score"`
	AvatarURL            *string `json:"avatar_url"`
	CountryCode          *string `json:"country_code"`
	University           *string `json:"university"`
	Bio                  *string `json:"bio"`
	HideFriendsAdded     bool    `json:"hide_friends_added"`
	HideWhoAddedMe       bool    `json:"hide_who_added_me"`
	JoinedDate           string  `json:"joined_date"`
	LastLogin            *string `json:"last_login,omitempty"`
	GlobalRank           int     `json:"global_rank"`
	ProblemsSolved       int     `json:"problems_solved"`
	ContestsParticipated int     `json:"contests_participated"`
	Friends              []string `json:"friends"`
	Followers            []string `json:"followers"`
	RankTitle            string   `json:"rank_title,omitempty"`
	LastRatingChange     *int     `json:"last_rating_change,omitempty"`
	LastRatedAt          *string  `json:"last_rated_at,omitempty"`
}

type RatingHistoryItem struct {
	ContestID   int64  `json:"contest_id"`
	ContestCode string `json:"contest_code"`
	ContestName string `json:"contest_name"`
	Date        string `json:"date"`
	OldRating   int    `json:"old_rating"`
	NewRating   int    `json:"new_rating"`
	Rank        int    `json:"rank"`
	Change      int    `json:"change"`
}

type DailyActivityItem struct {
	Date            string `json:"date"`
	SubmissionCount int    `json:"count"`
	AcceptedCount   int    `json:"accepted_count"`
	ProblemsSolved  int    `json:"problems_solved"`
}

type RatingDistributionBucket struct {
	Rating int `json:"rating"`
	Count  int `json:"count"`
}

type PastContestItem struct {
	ContestID     int64  `json:"contest_id"`
	ContestCode   string `json:"contest_code"`
	ContestName   string `json:"contest_name"`
	ContestType   string `json:"contest_type"`
	StartTime     string `json:"start_time"`
	Rank          *int   `json:"rank"`
	SolvedCount   int    `json:"solved_count"`
	TotalProblems int    `json:"total_problems"`
	OldRating     *int   `json:"old_rating"`
	NewRating     *int   `json:"new_rating"`
	RatingChange  *int   `json:"rating_change"`
}

type UserProfileResponse struct {
	User                     UserSummary                `json:"user"`
	RatingHistory            []RatingHistoryItem        `json:"rating_history"`
	DailyActivity            []DailyActivityItem        `json:"daily_activity"`
	SolvedRatingDistribution []RatingDistributionBucket `json:"solved_rating_distribution"`
	PastContests             []PastContestItem          `json:"past_contests"`
	FavoriteProblemCodes     []string                   `json:"favorites"`
	Submissions              []Submission               `json:"submissions"`
}

type UpdateUserProfileRequest struct {
	Username         string  `json:"username"`
	DisplayName      *string `json:"display_name"`
	Email            string  `json:"email"`
	AvatarURL        *string `json:"avatar_url"`
	CountryCode      *string `json:"country_code"`
	University       *string `json:"university"`
	Bio              *string `json:"bio"`
	HideFriendsAdded *bool   `json:"hide_friends_added"`
	HideWhoAddedMe   *bool   `json:"hide_who_added_me"`
}

type FriendToggleRequest struct {
	TargetUsername string `json:"target_username"`
}

type BookmarkToggleRequest struct {
	ProblemCode string `json:"problem_code"`
}

type UpdateUserRoleRequest struct {
	Role string `json:"role"`
}

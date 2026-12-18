package model

// ContestRatingUpdate represents a single participant's rating change for a contest.
type ContestRatingUpdate struct {
	UserID    int64  `json:"user_id"`
	Username  string `json:"username"`
	Rank      int    `json:"rank"`
	OldRating int    `json:"old_rating"`
	NewRating int    `json:"new_rating"`
	Change    int    `json:"change"`
	MaxRating int    `json:"max_rating"`
}

// ContestRatingResult represents the outcome of applying Elo ratings to a contest.
type ContestRatingResult struct {
	ContestID   int64                 `json:"contest_id"`
	ContestCode string                `json:"contest_code"`
	ContestName string                `json:"contest_name"`
	Updates     []ContestRatingUpdate `json:"updates"`
}

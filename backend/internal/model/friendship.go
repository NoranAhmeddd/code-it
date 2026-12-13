package model

// FriendUser represents an accepted friend in a user's friends list.
type FriendUser struct {
	UserID      int64   `json:"user_id"`
	Username    string  `json:"username"`
	DisplayName *string `json:"display_name"`
	AvatarURL   *string `json:"avatar_url"`
	Rating      int     `json:"rating"`
	RankTitle   string  `json:"rank_title"`
	Since       string  `json:"since"`
}

// FriendRequestItem represents a friend request or friendship record.
type FriendRequestItem struct {
	FriendshipID      int64   `json:"friendship_id"`
	RequesterUsername string  `json:"requester_username"`
	ReceiverUsername  string  `json:"receiver_username"`
	Status            string  `json:"status"`
	Direction         string  `json:"direction,omitempty"`
	CreatedAt         string  `json:"created_at"`
	AcceptedAt        *string `json:"accepted_at,omitempty"`
}

// FriendRequestsResponse bundles incoming and outgoing pending friend requests.
type FriendRequestsResponse struct {
	Incoming []FriendRequestItem `json:"incoming"`
	Outgoing []FriendRequestItem `json:"outgoing"`
}

// SendFriendRequestBody is the JSON payload for sending a friend request.
type SendFriendRequestBody struct {
	TargetUsername string `json:"target_username"`
}

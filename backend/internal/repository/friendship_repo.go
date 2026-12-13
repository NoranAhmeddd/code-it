package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

var (
	ErrSelfFriendRequest      = errors.New("cannot send a friend request to yourself")
	ErrDuplicateFriendRequest = errors.New("a pending friend request already exists between these users")
	ErrAlreadyFriends         = errors.New("users are already friends")
	ErrUserBlocked            = errors.New("cannot interact due to a blocked relationship")
	ErrFriendshipNotFound     = errors.New("friend request or friendship not found")
	ErrInvalidFriendshipState = errors.New("friend request is not in a pending state")
)

type FriendshipRepository struct {
	db *sql.DB
}

func NewFriendshipRepository(db *sql.DB) *FriendshipRepository {
	return &FriendshipRepository{db: db}
}

func (r *FriendshipRepository) resolvePair(ctx context.Context, q dbQuerier, userA, userB string) (int64, int64, error) {
	idA, err := resolveUserID(ctx, q, strings.TrimSpace(userA))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, 0, ErrNotFound
		}
		return 0, 0, err
	}
	idB, err := resolveUserID(ctx, q, strings.TrimSpace(userB))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, 0, ErrNotFound
		}
		return 0, 0, err
	}
	return idA, idB, nil
}

// SendFriendRequest creates a pending friend request from requesterUsername to targetUsername.
func (r *FriendshipRepository) SendFriendRequest(ctx context.Context, requesterUsername, targetUsername string) (*model.FriendRequestItem, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	reqName := strings.TrimSpace(requesterUsername)
	tgtName := strings.TrimSpace(targetUsername)
	if reqName == "" || tgtName == "" {
		return nil, ErrNotFound
	}
	if strings.EqualFold(reqName, tgtName) {
		return nil, ErrSelfFriendRequest
	}

	var item *model.FriendRequestItem
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		reqID, tgtID, err := r.resolvePair(ctx, tx, reqName, tgtName)
		if err != nil {
			return err
		}
		if reqID == tgtID {
			return ErrSelfFriendRequest
		}

		rows, err := tx.QueryContext(ctx, `
			SELECT friendship_id, requester_id, receiver_id, status
			FROM dbo.friendships WITH (UPDLOCK, HOLDLOCK)
			WHERE (requester_id = @p1 AND receiver_id = @p2)
			   OR (requester_id = @p2 AND receiver_id = @p1)
		`, reqID, tgtID)
		if err != nil {
			return err
		}

		var sameDirRejectedID int64
		for rows.Next() {
			var fID, rID, cID int64
			var status string
			if err := rows.Scan(&fID, &rID, &cID, &status); err != nil {
				rows.Close()
				return err
			}
			switch status {
			case "blocked":
				rows.Close()
				return ErrUserBlocked
			case "accepted":
				rows.Close()
				return ErrAlreadyFriends
			case "pending":
				rows.Close()
				return ErrDuplicateFriendRequest
			case "rejected":
				if rID == reqID && cID == tgtID {
					sameDirRejectedID = fID
				}
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()

		var fID int64
		var createdAt time.Time
		if sameDirRejectedID > 0 {
			err = tx.QueryRowContext(ctx, `
				UPDATE dbo.friendships
				SET status = 'pending', created_at = SYSDATETIMEOFFSET(), accepted_at = NULL
				OUTPUT INSERTED.friendship_id, INSERTED.created_at
				WHERE friendship_id = @p1
			`, sameDirRejectedID).Scan(&fID, &createdAt)
		} else {
			err = tx.QueryRowContext(ctx, `
				INSERT INTO dbo.friendships (requester_id, receiver_id, status)
				OUTPUT INSERTED.friendship_id, INSERTED.created_at
				VALUES (@p1, @p2, 'pending')
			`, reqID, tgtID).Scan(&fID, &createdAt)
		}
		if err != nil {
			return err
		}

		item = &model.FriendRequestItem{
			FriendshipID:      fID,
			RequesterUsername: reqName,
			ReceiverUsername:  tgtName,
			Status:            "pending",
			Direction:         "outgoing",
			CreatedAt:         formatTimeISO(createdAt),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return item, nil
}

// AcceptFriendRequest accepts a pending incoming friend request where actorUsername is the receiver.
func (r *FriendshipRepository) AcceptFriendRequest(ctx context.Context, actorUsername, requesterUsername string) (*model.FriendRequestItem, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	actor := strings.TrimSpace(actorUsername)
	requester := strings.TrimSpace(requesterUsername)
	if strings.EqualFold(actor, requester) {
		return nil, ErrSelfFriendRequest
	}

	var item *model.FriendRequestItem
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		actorID, reqID, err := r.resolvePair(ctx, tx, actor, requester)
		if err != nil {
			return err
		}

		var fID int64
		var status string
		var createdAt time.Time
		err = tx.QueryRowContext(ctx, `
			SELECT friendship_id, status, created_at
			FROM dbo.friendships WITH (UPDLOCK, HOLDLOCK)
			WHERE requester_id = @p1 AND receiver_id = @p2
		`, reqID, actorID).Scan(&fID, &status, &createdAt)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrFriendshipNotFound
		}
		if err != nil {
			return err
		}
		if status != "pending" {
			return ErrInvalidFriendshipState
		}

		var acceptedAt time.Time
		if err := tx.QueryRowContext(ctx, `
			UPDATE dbo.friendships
			SET status = 'accepted', accepted_at = SYSDATETIMEOFFSET()
			OUTPUT INSERTED.accepted_at
			WHERE friendship_id = @p1
		`, fID).Scan(&acceptedAt); err != nil {
			return err
		}

		accStr := formatTimeISO(acceptedAt)
		item = &model.FriendRequestItem{
			FriendshipID:      fID,
			RequesterUsername: requester,
			ReceiverUsername:  actor,
			Status:            "accepted",
			Direction:         "incoming",
			CreatedAt:         formatTimeISO(createdAt),
			AcceptedAt:        &accStr,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return item, nil
}

// RejectFriendRequest rejects a pending incoming friend request where actorUsername is the receiver.
func (r *FriendshipRepository) RejectFriendRequest(ctx context.Context, actorUsername, requesterUsername string) (*model.FriendRequestItem, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	actor := strings.TrimSpace(actorUsername)
	requester := strings.TrimSpace(requesterUsername)
	if strings.EqualFold(actor, requester) {
		return nil, ErrSelfFriendRequest
	}

	var item *model.FriendRequestItem
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		actorID, reqID, err := r.resolvePair(ctx, tx, actor, requester)
		if err != nil {
			return err
		}

		var fID int64
		var status string
		var createdAt time.Time
		err = tx.QueryRowContext(ctx, `
			SELECT friendship_id, status, created_at
			FROM dbo.friendships WITH (UPDLOCK, HOLDLOCK)
			WHERE requester_id = @p1 AND receiver_id = @p2
		`, reqID, actorID).Scan(&fID, &status, &createdAt)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrFriendshipNotFound
		}
		if err != nil {
			return err
		}
		if status != "pending" {
			return ErrInvalidFriendshipState
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE dbo.friendships SET status = 'rejected' WHERE friendship_id = @p1
		`, fID); err != nil {
			return err
		}

		item = &model.FriendRequestItem{
			FriendshipID:      fID,
			RequesterUsername: requester,
			ReceiverUsername:  actor,
			Status:            "rejected",
			Direction:         "incoming",
			CreatedAt:         formatTimeISO(createdAt),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return item, nil
}

// CancelFriendRequest cancels an outgoing pending friend request sent by actorUsername.
func (r *FriendshipRepository) CancelFriendRequest(ctx context.Context, actorUsername, targetUsername string) error {
	if r == nil || r.db == nil {
		return ErrNilDB
	}
	actor := strings.TrimSpace(actorUsername)
	target := strings.TrimSpace(targetUsername)
	if strings.EqualFold(actor, target) {
		return ErrSelfFriendRequest
	}

	return WithTx(ctx, r.db, func(tx *sql.Tx) error {
		actorID, tgtID, err := r.resolvePair(ctx, tx, actor, target)
		if err != nil {
			return err
		}

		var fID int64
		var status string
		err = tx.QueryRowContext(ctx, `
			SELECT friendship_id, status
			FROM dbo.friendships WITH (UPDLOCK, HOLDLOCK)
			WHERE requester_id = @p1 AND receiver_id = @p2
		`, actorID, tgtID).Scan(&fID, &status)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrFriendshipNotFound
		}
		if err != nil {
			return err
		}
		if status != "pending" {
			return ErrInvalidFriendshipState
		}

		_, err = tx.ExecContext(ctx, `DELETE FROM dbo.friendships WHERE friendship_id = @p1`, fID)
		return err
	})
}

// RemoveFriend deletes an accepted friendship between actorUsername and friendUsername.
func (r *FriendshipRepository) RemoveFriend(ctx context.Context, actorUsername, friendUsername string) error {
	if r == nil || r.db == nil {
		return ErrNilDB
	}
	actor := strings.TrimSpace(actorUsername)
	friend := strings.TrimSpace(friendUsername)
	if strings.EqualFold(actor, friend) {
		return ErrSelfFriendRequest
	}

	return WithTx(ctx, r.db, func(tx *sql.Tx) error {
		actorID, friendID, err := r.resolvePair(ctx, tx, actor, friend)
		if err != nil {
			return err
		}

		res, err := tx.ExecContext(ctx, `
			DELETE FROM dbo.friendships
			WHERE status = 'accepted'
			  AND ((requester_id = @p1 AND receiver_id = @p2)
			    OR (requester_id = @p2 AND receiver_id = @p1))
		`, actorID, friendID)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrFriendshipNotFound
		}
		return nil
	})
}

// GetFriends returns all accepted friends of username.
func (r *FriendshipRepository) GetFriends(ctx context.Context, username string) ([]model.FriendUser, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	userID, err := resolveUserID(ctx, r.db, strings.TrimSpace(username))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT
			u.user_id,
			u.username,
			up.display_name,
			up.avatar_url,
			u.rating,
			ISNULL(f.accepted_at, f.created_at) AS since
		FROM dbo.friendships f
		INNER JOIN dbo.users u
			ON u.user_id = CASE WHEN f.requester_id = @p1 THEN f.receiver_id ELSE f.requester_id END
		LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		WHERE f.status = 'accepted'
		  AND (f.requester_id = @p1 OR f.receiver_id = @p1)
		ORDER BY u.rating DESC, u.username ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	friends := make([]model.FriendUser, 0)
	for rows.Next() {
		var f model.FriendUser
		var displayName, avatarURL sql.NullString
		var since time.Time
		if err := rows.Scan(&f.UserID, &f.Username, &displayName, &avatarURL, &f.Rating, &since); err != nil {
			return nil, err
		}
		f.DisplayName = nullStrToPtr(displayName)
		f.AvatarURL = nullStrToPtr(avatarURL)
		f.RankTitle = RatingRankTitle(f.Rating)
		f.Since = formatTimeISO(since)
		friends = append(friends, f)
	}
	return friends, rows.Err()
}

// GetFriendRequests returns incoming and outgoing pending friend requests for username.
func (r *FriendshipRepository) GetFriendRequests(ctx context.Context, username string) (*model.FriendRequestsResponse, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	userID, err := resolveUserID(ctx, r.db, strings.TrimSpace(username))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT
			f.friendship_id,
			u_req.username AS requester_username,
			u_rec.username AS receiver_username,
			f.status,
			f.created_at,
			CASE WHEN f.receiver_id = @p1 THEN 'incoming' ELSE 'outgoing' END AS direction
		FROM dbo.friendships f
		INNER JOIN dbo.users u_req ON u_req.user_id = f.requester_id
		INNER JOIN dbo.users u_rec ON u_rec.user_id = f.receiver_id
		WHERE f.status = 'pending'
		  AND (f.requester_id = @p1 OR f.receiver_id = @p1)
		ORDER BY f.created_at DESC, f.friendship_id DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resp := &model.FriendRequestsResponse{
		Incoming: []model.FriendRequestItem{},
		Outgoing: []model.FriendRequestItem{},
	}
	for rows.Next() {
		var item model.FriendRequestItem
		var createdAt time.Time
		if err := rows.Scan(
			&item.FriendshipID,
			&item.RequesterUsername,
			&item.ReceiverUsername,
			&item.Status,
			&createdAt,
			&item.Direction,
		); err != nil {
			return nil, err
		}
		item.CreatedAt = formatTimeISO(createdAt)
		if item.Direction == "incoming" {
			resp.Incoming = append(resp.Incoming, item)
		} else {
			resp.Outgoing = append(resp.Outgoing, item)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return resp, nil
}

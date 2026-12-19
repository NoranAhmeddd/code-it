package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	mssql "github.com/microsoft/go-mssqldb"
)

var (
	ErrDuplicateUsername = errors.New("username already exists")
	ErrDuplicateEmail    = errors.New("email already exists")
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) loadFriendshipsMaps(ctx context.Context) (map[int64][]string, map[int64][]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT f.requester_id, u_req.username, f.receiver_id, u_rec.username
		FROM dbo.friendships f
		INNER JOIN dbo.users u_req ON u_req.user_id = f.requester_id
		INNER JOIN dbo.users u_rec ON u_rec.user_id = f.receiver_id
		WHERE f.status = 'accepted'
	`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	following := make(map[int64][]string)
	followers := make(map[int64][]string)
	for rows.Next() {
		var reqID, recID int64
		var reqName, recName string
		if err := rows.Scan(&reqID, &reqName, &recID, &recName); err != nil {
			return nil, nil, err
		}
		following[reqID] = append(following[reqID], recName)
		followers[recID] = append(followers[recID], reqName)
	}
	return following, followers, rows.Err()
}

func (r *UserRepository) GetAllUsers(ctx context.Context, search, countryCode string) ([]model.UserSummary, error) {
	query := `
		WITH ranked AS (
			SELECT
				u.user_id,
				u.username,
				up.display_name,
				u.email,
				r.role_name AS role,
				u.is_active,
				u.rating,
				u.max_rating,
				u.contribution_score,
				up.avatar_url,
				up.country_code,
				up.university,
				up.bio,
				ISNULL(up.hide_friends_added, 0) AS hide_friends_added,
				ISNULL(up.hide_who_added_me, 0) AS hide_who_added_me,
				u.created_at,
				u.last_login,
				CAST(DENSE_RANK() OVER (ORDER BY u.rating DESC) AS INT) AS global_rank,
				ISNULL((SELECT COUNT(*) FROM dbo.user_problem_progress upp WHERE upp.user_id = u.user_id AND upp.is_solved = 1), 0) AS problems_solved,
				ISNULL((SELECT COUNT(*) FROM dbo.contest_participants cp WHERE cp.user_id = u.user_id), 0) AS contests_participated
			FROM dbo.users u
			INNER JOIN dbo.roles r ON r.role_id = u.role_id
			LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		)
		SELECT
			user_id, username, display_name, email, role, is_active, rating, max_rating,
			contribution_score, avatar_url, country_code, university, bio,
			hide_friends_added, hide_who_added_me, created_at, last_login,
			global_rank, problems_solved, contests_participated
		FROM ranked
		WHERE (@p1 = '' OR LOWER(username) LIKE '%' + LOWER(@p1) + '%' OR LOWER(ISNULL(display_name, '')) LIKE '%' + LOWER(@p1) + '%')
		  AND (@p2 = '' OR LOWER(ISNULL(country_code, '')) = LOWER(@p2))
		ORDER BY rating DESC, user_id ASC;
	`

	rows, err := r.db.QueryContext(ctx, query, strings.TrimSpace(search), strings.TrimSpace(countryCode))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	following, followers, err := r.loadFriendshipsMaps(ctx)
	if err != nil {
		return nil, err
	}

	users := make([]model.UserSummary, 0)
	for rows.Next() {
		var u model.UserSummary
		var displayName, avatarURL, country, university, bio sql.NullString
		var createdAt time.Time
		var lastLogin sql.NullTime

		if err := rows.Scan(
			&u.UserID, &u.Username, &displayName, &u.Email, &u.Role, &u.IsActive,
			&u.Rating, &u.MaxRating, &u.ContributionScore, &avatarURL, &country,
			&university, &bio, &u.HideFriendsAdded, &u.HideWhoAddedMe,
			&createdAt, &lastLogin, &u.GlobalRank, &u.ProblemsSolved, &u.ContestsParticipated,
		); err != nil {
			return nil, err
		}

		u.DisplayName = nullStrToPtr(displayName)
		u.AvatarURL = nullStrToPtr(avatarURL)
		u.CountryCode = nullStrToPtr(country)
		u.University = nullStrToPtr(university)
		u.Bio = nullStrToPtr(bio)
		u.JoinedDate = formatTimeISO(createdAt)
		u.LastLogin = nullTimeToPtr(lastLogin)
		u.Friends = following[u.UserID]
		if u.Friends == nil {
			u.Friends = []string{}
		}
		u.Followers = followers[u.UserID]
		if u.Followers == nil {
			u.Followers = []string{}
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *UserRepository) GetUserProfile(ctx context.Context, username string) (*model.UserProfileResponse, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	query := `
		WITH ranked AS (
			SELECT
				u.user_id,
				u.username,
				up.display_name,
				u.email,
				r.role_name AS role,
				u.is_active,
				u.rating,
				u.max_rating,
				u.contribution_score,
				up.avatar_url,
				up.country_code,
				up.university,
				up.bio,
				ISNULL(up.hide_friends_added, 0) AS hide_friends_added,
				ISNULL(up.hide_who_added_me, 0) AS hide_who_added_me,
				u.created_at,
				u.last_login,
				CAST(DENSE_RANK() OVER (ORDER BY u.rating DESC) AS INT) AS global_rank,
				ISNULL((SELECT COUNT(*) FROM dbo.user_problem_progress upp WHERE upp.user_id = u.user_id AND upp.is_solved = 1), 0) AS problems_solved,
				ISNULL((SELECT COUNT(*) FROM dbo.contest_participants cp WHERE cp.user_id = u.user_id), 0) AS contests_participated
			FROM dbo.users u
			INNER JOIN dbo.roles r ON r.role_id = u.role_id
			LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		)
		SELECT
			user_id, username, display_name, email, role, is_active, rating, max_rating,
			contribution_score, avatar_url, country_code, university, bio,
			hide_friends_added, hide_who_added_me, created_at, last_login,
			global_rank, problems_solved, contests_participated
		FROM ranked
		WHERE username = @p1;
	`

	var u model.UserSummary
	var displayName, avatarURL, country, university, bio sql.NullString
	var createdAt time.Time
	var lastLogin sql.NullTime

	err := r.db.QueryRowContext(ctx, query, username).Scan(
		&u.UserID, &u.Username, &displayName, &u.Email, &u.Role, &u.IsActive,
		&u.Rating, &u.MaxRating, &u.ContributionScore, &avatarURL, &country,
		&university, &bio, &u.HideFriendsAdded, &u.HideWhoAddedMe,
		&createdAt, &lastLogin, &u.GlobalRank, &u.ProblemsSolved, &u.ContestsParticipated,
	)
	if err != nil {
		return nil, err
	}

	u.DisplayName = nullStrToPtr(displayName)
	u.AvatarURL = nullStrToPtr(avatarURL)
	u.CountryCode = nullStrToPtr(country)
	u.University = nullStrToPtr(university)
	u.Bio = nullStrToPtr(bio)
	u.JoinedDate = formatTimeISO(createdAt)
	u.LastLogin = nullTimeToPtr(lastLogin)

	following, followers, err := r.loadFriendshipsMaps(ctx)
	if err != nil {
		return nil, err
	}
	u.Friends = following[u.UserID]
	if u.Friends == nil {
		u.Friends = []string{}
	}
	u.Followers = followers[u.UserID]
	if u.Followers == nil {
		u.Followers = []string{}
	}

	resp := &model.UserProfileResponse{
		User:                     u,
		RatingHistory:            []model.RatingHistoryItem{},
		DailyActivity:            []model.DailyActivityItem{},
		SolvedRatingDistribution: []model.RatingDistributionBucket{},
		PastContests:             []model.PastContestItem{},
		FavoriteProblemCodes:     []string{},
		Submissions:              []model.Submission{},
	}

	// Rating history
	rhRows, err := r.db.QueryContext(ctx, `
		SELECT urh.contest_id, c.contest_code, c.contest_name, urh.rated_at,
		       urh.old_rating, urh.new_rating, urh.rank
		FROM dbo.user_rating_history urh
		INNER JOIN dbo.contests c ON c.contest_id = urh.contest_id
		WHERE urh.user_id = @p1
		ORDER BY urh.rated_at ASC
	`, u.UserID)
	if err != nil {
		return nil, err
	}
	defer rhRows.Close()
	for rhRows.Next() {
		var item model.RatingHistoryItem
		var ratedAt time.Time
		if err := rhRows.Scan(&item.ContestID, &item.ContestCode, &item.ContestName, &ratedAt, &item.OldRating, &item.NewRating, &item.Rank); err != nil {
			return nil, err
		}
		item.Date = ratedAt.UTC().Format("2006-01-02")
		item.Change = item.NewRating - item.OldRating
		resp.RatingHistory = append(resp.RatingHistory, item)
	}
	if err := rhRows.Err(); err != nil {
		return nil, err
	}

	// Daily activity (for heatmap)
	actRows, err := r.db.QueryContext(ctx, `
		SELECT activity_date, submission_count, accepted_count, problems_solved
		FROM dbo.user_daily_activity
		WHERE user_id = @p1
		  AND activity_date >= DATEADD(DAY, -365, CAST(SYSUTCDATETIME() AS DATE))
		ORDER BY activity_date ASC
	`, u.UserID)
	if err != nil {
		return nil, err
	}
	defer actRows.Close()
	for actRows.Next() {
		var item model.DailyActivityItem
		var dt time.Time
		if err := actRows.Scan(&dt, &item.SubmissionCount, &item.AcceptedCount, &item.ProblemsSolved); err != nil {
			return nil, err
		}
		item.Date = dt.Format("2006-01-02")
		resp.DailyActivity = append(resp.DailyActivity, item)
	}
	if err := actRows.Err(); err != nil {
		return nil, err
	}

	// Solved rating distribution
	distRows, err := r.db.QueryContext(ctx, `
		SELECT ISNULL(p.difficulty_rating, 800) AS rating, COUNT(*) AS cnt
		FROM dbo.user_problem_progress upp
		INNER JOIN dbo.problems p ON p.problem_id = upp.problem_id
		WHERE upp.user_id = @p1 AND upp.is_solved = 1
		GROUP BY ISNULL(p.difficulty_rating, 800)
		ORDER BY rating ASC
	`, u.UserID)
	if err != nil {
		return nil, err
	}
	defer distRows.Close()
	for distRows.Next() {
		var b model.RatingDistributionBucket
		if err := distRows.Scan(&b.Rating, &b.Count); err != nil {
			return nil, err
		}
		resp.SolvedRatingDistribution = append(resp.SolvedRatingDistribution, b)
	}
	if err := distRows.Err(); err != nil {
		return nil, err
	}

	// Past contests
	pcRows, err := r.db.QueryContext(ctx, `
		SELECT c.contest_id, c.contest_code, c.contest_name, c.contest_type, c.start_time,
		       cp.final_rank, cp.problems_solved,
		       (SELECT COUNT(*) FROM dbo.contest_problems cprob WHERE cprob.contest_id = c.contest_id) AS total_problems,
		       urh.old_rating, urh.new_rating
		FROM dbo.contest_participants cp
		INNER JOIN dbo.contests c ON c.contest_id = cp.contest_id
		LEFT JOIN dbo.user_rating_history urh ON urh.contest_id = c.contest_id AND urh.user_id = cp.user_id
		WHERE cp.user_id = @p1 AND c.status = 'past'
		ORDER BY c.start_time DESC
	`, u.UserID)
	if err != nil {
		return nil, err
	}
	defer pcRows.Close()
	for pcRows.Next() {
		var item model.PastContestItem
		var st time.Time
		var rank, oldR, newR sql.NullInt64
		if err := pcRows.Scan(
			&item.ContestID, &item.ContestCode, &item.ContestName, &item.ContestType, &st,
			&rank, &item.SolvedCount, &item.TotalProblems, &oldR, &newR,
		); err != nil {
			return nil, err
		}
		item.StartTime = formatTimeISO(st)
		item.Rank = nullIntPtr(rank)
		item.OldRating = nullIntPtr(oldR)
		item.NewRating = nullIntPtr(newR)
		if oldR.Valid && newR.Valid {
			chg := int(newR.Int64 - oldR.Int64)
			item.RatingChange = &chg
		}
		resp.PastContests = append(resp.PastContests, item)
	}
	if err := pcRows.Err(); err != nil {
		return nil, err
	}

	// Bookmarks / favorites
	bmRows, err := r.db.QueryContext(ctx, `
		SELECT p.problem_code
		FROM dbo.bookmarks b
		INNER JOIN dbo.problems p ON p.problem_id = b.problem_id
		WHERE b.user_id = @p1
		ORDER BY b.created_at DESC
	`, u.UserID)
	if err != nil {
		return nil, err
	}
	defer bmRows.Close()
	for bmRows.Next() {
		var code string
		if err := bmRows.Scan(&code); err != nil {
			return nil, err
		}
		resp.FavoriteProblemCodes = append(resp.FavoriteProblemCodes, code)
	}
	if err := bmRows.Err(); err != nil {
		return nil, err
	}

	// Recent user submissions
	subRepo := NewSubmissionRepository(r.db)
	subs, err := subRepo.GetSubmissions(ctx, username, "", "")
	if err != nil {
		return nil, err
	}
	resp.Submissions = subs

	return resp, nil
}

func (r *UserRepository) UpdateUserProfile(ctx context.Context, currentUsername string, req model.UpdateUserProfileRequest) (*model.UserProfileResponse, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	userID, err := resolveUserID(ctx, tx, currentUsername)
	if err != nil {
		return nil, err
	}

	newUsername := strings.TrimSpace(req.Username)
	if newUsername == "" {
		newUsername = currentUsername
	}
	newEmail := strings.TrimSpace(req.Email)
	if newEmail != "" {
		if _, err := tx.ExecContext(ctx, `
			UPDATE dbo.users
			SET username = @p2, email = @p3, updated_at = SYSDATETIMEOFFSET()
			WHERE user_id = @p1
		`, userID, newUsername, newEmail); err != nil {
			return nil, err
		}
	} else if newUsername != currentUsername {
		if _, err := tx.ExecContext(ctx, `
			UPDATE dbo.users
			SET username = @p2, updated_at = SYSDATETIMEOFFSET()
			WHERE user_id = @p1
		`, userID, newUsername); err != nil {
			return nil, err
		}
	}

	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.user_profiles WHERE user_id = @p1`, userID).Scan(&exists); err != nil {
		return nil, err
	}

	hideFriends := false
	if req.HideFriendsAdded != nil {
		hideFriends = *req.HideFriendsAdded
	}
	hideFollowers := false
	if req.HideWhoAddedMe != nil {
		hideFollowers = *req.HideWhoAddedMe
	}

	if exists == 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO dbo.user_profiles (
				user_id, display_name, avatar_url, country_code, university, bio,
				hide_friends_added, hide_who_added_me
			) VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8)
		`, userID, req.DisplayName, req.AvatarURL, req.CountryCode, req.University, req.Bio, hideFriends, hideFollowers); err != nil {
			return nil, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			UPDATE dbo.user_profiles
			SET display_name = COALESCE(@p2, display_name),
			    avatar_url = COALESCE(@p3, avatar_url),
			    country_code = COALESCE(@p4, country_code),
			    university = COALESCE(@p5, university),
			    bio = COALESCE(@p6, bio),
			    hide_friends_added = COALESCE(@p7, hide_friends_added),
			    hide_who_added_me = COALESCE(@p8, hide_who_added_me),
			    updated_at = SYSDATETIMEOFFSET()
			WHERE user_id = @p1
		`, userID, req.DisplayName, req.AvatarURL, req.CountryCode, req.University, req.Bio, req.HideFriendsAdded, req.HideWhoAddedMe); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetUserProfile(ctx, newUsername)
}

func (r *UserRepository) ToggleFriend(ctx context.Context, actorUsername, targetUsername string) (bool, error) {
	actorID, err := resolveUserID(ctx, r.db, actorUsername)
	if err != nil {
		return false, err
	}
	targetID, err := resolveUserID(ctx, r.db, targetUsername)
	if err != nil {
		return false, err
	}
	if actorID == targetID {
		return false, fmt.Errorf("cannot add self as friend")
	}

	var count int
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM dbo.friendships WHERE requester_id = @p1 AND receiver_id = @p2
	`, actorID, targetID).Scan(&count); err != nil {
		return false, err
	}

	if count > 0 {
		_, err = r.db.ExecContext(ctx, `
			DELETE FROM dbo.friendships WHERE requester_id = @p1 AND receiver_id = @p2
		`, actorID, targetID)
		return false, err
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO dbo.friendships (requester_id, receiver_id, status, accepted_at)
		VALUES (@p1, @p2, 'accepted', SYSDATETIMEOFFSET())
	`, actorID, targetID)
	return true, err
}

func (r *UserRepository) ToggleBookmark(ctx context.Context, username, problemCodeOrID string) (bool, error) {
	userID, err := resolveUserID(ctx, r.db, username)
	if err != nil {
		return false, err
	}
	problemID, err := resolveProblemID(ctx, r.db, problemCodeOrID)
	if err != nil {
		return false, err
	}

	var count int
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM dbo.bookmarks WHERE user_id = @p1 AND problem_id = @p2
	`, userID, problemID).Scan(&count); err != nil {
		return false, err
	}

	if count > 0 {
		_, err = r.db.ExecContext(ctx, `
			DELETE FROM dbo.bookmarks WHERE user_id = @p1 AND problem_id = @p2
		`, userID, problemID)
		return false, err
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO dbo.bookmarks (user_id, problem_id) VALUES (@p1, @p2)
	`, userID, problemID)
	return true, err
}

func (r *UserRepository) UpdateUserRole(ctx context.Context, userID int64, roleName string) error {
	var roleID int
	if err := r.db.QueryRowContext(ctx, `SELECT role_id FROM dbo.roles WHERE LOWER(role_name) = LOWER(@p1)`, roleName).Scan(&roleID); err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE dbo.users SET role_id = @p2, updated_at = SYSDATETIMEOFFSET() WHERE user_id = @p1
	`, userID, roleID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *UserRepository) ToggleBanUser(ctx context.Context, userID int64) (bool, error) {
	var isActive bool
	err := r.db.QueryRowContext(ctx, `
		UPDATE dbo.users
		SET is_active = CASE WHEN is_active = 1 THEN 0 ELSE 1 END,
		    updated_at = SYSDATETIMEOFFSET()
		OUTPUT INSERTED.is_active
		WHERE user_id = @p1
	`, userID).Scan(&isActive)
	return isActive, err
}

// CreateUser inserts a new user and assigns the existing 'User' role from dbo.roles.
func (r *UserRepository) CreateUser(ctx context.Context, username, email, passwordHash string, displayName *string) (*model.UserAuth, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	cleanUsername := strings.TrimSpace(username)
	cleanEmail := strings.TrimSpace(email)

	var created model.UserAuth
	err := WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var existingUsername, existingEmail string
		err := tx.QueryRowContext(ctx, `
			SELECT TOP 1 username, email
			FROM dbo.users
			WHERE LOWER(username) = LOWER(@p1) OR LOWER(email) = LOWER(@p2)
		`, cleanUsername, cleanEmail).Scan(&existingUsername, &existingEmail)
		if err == nil {
			if strings.EqualFold(existingEmail, cleanEmail) {
				return ErrDuplicateEmail
			}
			return ErrDuplicateUsername
		}
		if err != sql.ErrNoRows {
			return err
		}

		var roleID int
		var roleName string
		if err := tx.QueryRowContext(ctx, `
			SELECT role_id, role_name
			FROM dbo.roles
			WHERE LOWER(role_name) = LOWER(@p1)
		`, model.RoleUser).Scan(&roleID, &roleName); err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("default role %q not found in dbo.roles", model.RoleUser)
			}
			return err
		}

		created.Username = cleanUsername
		created.Email = cleanEmail
		created.PasswordHash = passwordHash
		created.Role = roleName

		if err := tx.QueryRowContext(ctx, `
			INSERT INTO dbo.users (role_id, username, email, password_hash, is_active, is_email_verified)
			OUTPUT INSERTED.user_id, INSERTED.is_active, INSERTED.is_email_verified, INSERTED.rating, INSERTED.max_rating
			VALUES (@p1, @p2, @p3, @p4, 1, 0)
		`, roleID, cleanUsername, cleanEmail, passwordHash).Scan(
			&created.UserID, &created.IsActive, &created.IsEmailVerified, &created.Rating, &created.MaxRating,
		); err != nil {
			var sqlErr mssql.Error
			if errors.As(err, &sqlErr) && (sqlErr.Number == 2627 || sqlErr.Number == 2601) {
				if strings.Contains(strings.ToLower(sqlErr.Message), "email") {
					return ErrDuplicateEmail
				}
				return ErrDuplicateUsername
			}
			return err
		}

		var cleanDisplayName *string
		if displayName != nil {
			if trimmed := strings.TrimSpace(*displayName); trimmed != "" {
				cleanDisplayName = &trimmed
			}
		}
		created.DisplayName = cleanDisplayName

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO dbo.user_profiles (user_id, display_name)
			VALUES (@p1, @p2)
		`, created.UserID, cleanDisplayName); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &created, nil
}

// GetUserByEmail retrieves authentication details, including password hash, role name, and active status.
func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*model.UserAuth, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}

	cleanEmail := strings.TrimSpace(email)
	if cleanEmail == "" {
		return nil, ErrNotFound
	}

	var u model.UserAuth
	var displayName sql.NullString

	err := r.db.QueryRowContext(ctx, `
		SELECT u.user_id, u.username, u.email, up.display_name, u.password_hash,
		       r.role_name, u.is_active, u.is_email_verified, u.rating, u.max_rating
		FROM dbo.users u
		INNER JOIN dbo.roles r ON r.role_id = u.role_id
		LEFT JOIN dbo.user_profiles up ON up.user_id = u.user_id
		WHERE LOWER(u.email) = LOWER(@p1)
	`, cleanEmail).Scan(
		&u.UserID, &u.Username, &u.Email, &displayName, &u.PasswordHash,
		&u.Role, &u.IsActive, &u.IsEmailVerified, &u.Rating, &u.MaxRating,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	u.DisplayName = nullStrToPtr(displayName)
	return &u, nil
}

// UpdateLastLogin updates the user's last_login timestamp and returns ErrNotFound if no user matches.
func (r *UserRepository) UpdateLastLogin(ctx context.Context, userID int64) error {
	if r == nil || r.db == nil {
		return ErrNilDB
	}

	res, err := r.db.ExecContext(ctx, `
		UPDATE dbo.users
		SET last_login = SYSDATETIMEOFFSET(), updated_at = SYSDATETIMEOFFSET()
		WHERE user_id = @p1
	`, userID)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

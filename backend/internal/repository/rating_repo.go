package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

var (
	ErrContestAlreadyRated = errors.New("ratings have already been applied for this contest")
	ErrContestNotRated     = errors.New("contest is not rated")
	ErrStandingsNotReady   = errors.New("contest participant ranks are not finalized")
)

// ContestRatingParticipant holds participant data needed to calculate Elo ratings.
type ContestRatingParticipant struct {
	UserID    int64
	Username  string
	Rank      int
	Rating    int
	MaxRating int
}

// ContestRatingSnapshot bundles contest metadata and ranked participants inside a rating transaction.
type ContestRatingSnapshot struct {
	ContestID    int64
	ContestCode  string
	ContestName  string
	IsRated      bool
	Status       string
	Participants []ContestRatingParticipant
}

// ApplyContestRatingsTx atomically calculates and persists Elo rating updates
// into dbo.users and dbo.user_rating_history for a rated contest.
func (r *ContestRepository) ApplyContestRatingsTx(
	ctx context.Context,
	idOrCode string,
	computeFn func(*ContestRatingSnapshot) ([]model.ContestRatingUpdate, error),
) (*model.ContestRatingResult, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	clean := strings.TrimSpace(idOrCode)
	if clean == "" {
		return nil, ErrNotFound
	}

	contestID, err := resolveContestID(ctx, r.db, clean)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var result *model.ContestRatingResult
	err = WithTx(ctx, r.db, func(tx *sql.Tx) error {
		lockResource := fmt.Sprintf("contest_ratings_%d", contestID)
		var lockRes int
		if err := tx.QueryRowContext(ctx, `
			DECLARE @res INT;
			EXEC @res = sp_getapplock
				@Resource = @p1,
				@LockMode = 'Exclusive',
				@LockOwner = 'Transaction',
				@LockTimeout = 10000;
			SELECT @res;
		`, lockResource).Scan(&lockRes); err != nil {
			return fmt.Errorf("acquire contest rating lock: %w", err)
		}
		if lockRes < 0 {
			return fmt.Errorf("failed to acquire contest rating lock (code %d)", lockRes)
		}

		snap := &ContestRatingSnapshot{}
		err := tx.QueryRowContext(ctx, `
			SELECT contest_id, contest_code, contest_name, is_rated, status
			FROM dbo.contests
			WHERE contest_id = @p1
		`, contestID).Scan(
			&snap.ContestID, &snap.ContestCode, &snap.ContestName, &snap.IsRated, &snap.Status,
		)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if !snap.IsRated {
			return ErrContestNotRated
		}

		var existingCount int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM dbo.user_rating_history WHERE contest_id = @p1
		`, contestID).Scan(&existingCount); err != nil {
			return err
		}
		if existingCount > 0 {
			return ErrContestAlreadyRated
		}

		rows, err := tx.QueryContext(ctx, `
			SELECT cp.user_id, u.username, ISNULL(cp.final_rank, 0) AS final_rank, u.rating, u.max_rating
			FROM dbo.contest_participants cp
			INNER JOIN dbo.users u ON u.user_id = cp.user_id
			WHERE cp.contest_id = @p1
			ORDER BY ISNULL(cp.final_rank, 0) ASC, cp.user_id ASC
		`, contestID)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var p ContestRatingParticipant
			if err := rows.Scan(&p.UserID, &p.Username, &p.Rank, &p.Rating, &p.MaxRating); err != nil {
				return err
			}
			if p.Rank <= 0 {
				return ErrStandingsNotReady
			}
			snap.Participants = append(snap.Participants, p)
		}
		if err := rows.Err(); err != nil {
			return err
		}

		updates, err := computeFn(snap)
		if err != nil {
			return err
		}

		for _, upd := range updates {
			if _, err := tx.ExecContext(ctx, `
				UPDATE dbo.users
				SET rating = @p1,
				    max_rating = CASE WHEN @p2 > max_rating THEN @p2 ELSE max_rating END,
				    updated_at = SYSDATETIMEOFFSET()
				WHERE user_id = @p3
			`, upd.NewRating, upd.MaxRating, upd.UserID); err != nil {
				return err
			}

			if _, err := tx.ExecContext(ctx, `
				INSERT INTO dbo.user_rating_history (user_id, contest_id, old_rating, new_rating, rank, rated_at)
				VALUES (@p1, @p2, @p3, @p4, @p5, SYSDATETIMEOFFSET())
			`, upd.UserID, contestID, upd.OldRating, upd.NewRating, upd.Rank); err != nil {
				return err
			}
		}

		result = &model.ContestRatingResult{
			ContestID:   snap.ContestID,
			ContestCode: snap.ContestCode,
			ContestName: snap.ContestName,
			Updates:     updates,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

// GetContestRatings returns stored rating history entries for a contest.
func (r *ContestRepository) GetContestRatings(ctx context.Context, idOrCode string) (*model.ContestRatingResult, error) {
	if r == nil || r.db == nil {
		return nil, ErrNilDB
	}
	clean := strings.TrimSpace(idOrCode)
	if clean == "" {
		return nil, ErrNotFound
	}

	meta, err := r.ResolveContestMeta(ctx, clean)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT urh.user_id, u.username, urh.rank, urh.old_rating, urh.new_rating, u.max_rating
		FROM dbo.user_rating_history urh
		INNER JOIN dbo.users u ON u.user_id = urh.user_id
		WHERE urh.contest_id = @p1
		ORDER BY urh.rank ASC, urh.user_id ASC
	`, meta.ContestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	updates := make([]model.ContestRatingUpdate, 0)
	for rows.Next() {
		var u model.ContestRatingUpdate
		if err := rows.Scan(&u.UserID, &u.Username, &u.Rank, &u.OldRating, &u.NewRating, &u.MaxRating); err != nil {
			return nil, err
		}
		u.Change = u.NewRating - u.OldRating
		updates = append(updates, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &model.ContestRatingResult{
		ContestID:   meta.ContestID,
		ContestCode: meta.ContestCode,
		ContestName: meta.ContestName,
		Updates:     updates,
	}, nil
}

package service

import (
	"context"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
)

// ContestRatingStore abstracts database operations required by ContestRatingService.
type ContestRatingStore interface {
	ApplyContestRatingsTx(
		ctx context.Context,
		idOrCode string,
		computeFn func(*repository.ContestRatingSnapshot) ([]model.ContestRatingUpdate, error),
	) (*model.ContestRatingResult, error)
	GetContestRatings(ctx context.Context, idOrCode string) (*model.ContestRatingResult, error)
}

// StandingsRecalculator abstracts standings recalculation prior to rating finalization.
type StandingsRecalculator interface {
	RecalculateAndBroadcast(ctx context.Context, idOrCode string, triggeredBySubmissionID *int64) (*model.ContestStandingsResponse, error)
}

// ContestRatingService coordinates Elo rating calculation and historical persistence for contests.
type ContestRatingService struct {
	store     ContestRatingStore
	standings StandingsRecalculator
	cfg       EloConfig
}

// NewContestRatingService constructs a ContestRatingService with DefaultEloConfig.
func NewContestRatingService(store ContestRatingStore, standings StandingsRecalculator) *ContestRatingService {
	return &ContestRatingService{
		store:     store,
		standings: standings,
		cfg:       DefaultEloConfig(),
	}
}

// NewContestRatingServiceWithConfig constructs a ContestRatingService with a custom EloConfig.
func NewContestRatingServiceWithConfig(store ContestRatingStore, standings StandingsRecalculator, cfg EloConfig) *ContestRatingService {
	return &ContestRatingService{
		store:     store,
		standings: standings,
		cfg:       cfg,
	}
}

// FinalizeContestRatings recalculates contest standings (if configured), computes Elo rating
// changes, updates participant ratings, and stores rating history records.
func (s *ContestRatingService) FinalizeContestRatings(ctx context.Context, idOrCode string) (*model.ContestRatingResult, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}

	if s.standings != nil {
		if _, err := s.standings.RecalculateAndBroadcast(ctx, idOrCode, nil); err != nil {
			return nil, err
		}
	}

	return s.store.ApplyContestRatingsTx(ctx, idOrCode, func(snap *repository.ContestRatingSnapshot) ([]model.ContestRatingUpdate, error) {
		participants := make([]EloParticipant, len(snap.Participants))
		for i, p := range snap.Participants {
			participants[i] = EloParticipant{
				UserID:    p.UserID,
				Username:  p.Username,
				Rank:      p.Rank,
				Rating:    p.Rating,
				MaxRating: p.MaxRating,
			}
		}
		return CalculateEloRatings(participants, s.cfg), nil
	})
}

// GetContestRatings returns stored rating history entries for a contest.
func (s *ContestRatingService) GetContestRatings(ctx context.Context, idOrCode string) (*model.ContestRatingResult, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	return s.store.GetContestRatings(ctx, idOrCode)
}

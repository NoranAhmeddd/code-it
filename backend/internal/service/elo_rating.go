package service

import (
	"math"
	"sort"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

const (
	// DefaultInitialRating is the starting Elo rating for uninitialized users.
	DefaultInitialRating = 1500
	// DefaultMinRating is the lower bound enforced on all ratings (matches DB constraint >= 0).
	DefaultMinRating = 0
	// DefaultMaxRating is the upper bound enforced on all ratings.
	DefaultMaxRating = 4000
	// DefaultEloKFactor is the standard K-factor used for competitive programming Elo updates.
	DefaultEloKFactor = 32.0
)

// EloConfig configures initial rating, rating boundaries, and K-factor sensitivity.
type EloConfig struct {
	InitialRating int
	MinRating     int
	MaxRating     int
	KFactor       float64
}

// DefaultEloConfig returns the standard Elo configuration.
func DefaultEloConfig() EloConfig {
	return EloConfig{
		InitialRating: DefaultInitialRating,
		MinRating:     DefaultMinRating,
		MaxRating:     DefaultMaxRating,
		KFactor:       DefaultEloKFactor,
	}
}

// EloParticipant represents a ranked contest participant entering Elo calculation.
type EloParticipant struct {
	UserID    int64
	Username  string
	Rank      int
	Rating    int
	MaxRating int
}

// ExpectedScore returns the standard Elo expected score in [0, 1] for ratingA against ratingB.
func ExpectedScore(ratingA, ratingB int) float64 {
	return 1.0 / (1.0 + math.Pow(10.0, float64(ratingB-ratingA)/400.0))
}

// NormalizeInitialRating ensures an uninitialized or out-of-bounds rating is
// mapped to InitialRating and clamped within [MinRating, MaxRating].
func (c EloConfig) NormalizeInitialRating(rating int) int {
	if rating <= 0 {
		rating = c.InitialRating
	}
	return c.ClampRating(rating)
}

// ClampRating bounds a rating value within [MinRating, MaxRating].
func (c EloConfig) ClampRating(rating int) int {
	if rating < c.MinRating {
		return c.MinRating
	}
	if c.MaxRating > c.MinRating && rating > c.MaxRating {
		return c.MaxRating
	}
	return rating
}

// CalculateEloRatings computes multi-player pairwise Elo rating updates for a contest.
// Tied ranks receive equal actual score (0.5 per tied opponent). Ratings are clamped
// to [MinRating, MaxRating] and returned deterministically ordered by Rank ASC, UserID ASC.
func CalculateEloRatings(participants []EloParticipant, cfg EloConfig) []model.ContestRatingUpdate {
	if cfg.InitialRating <= 0 {
		cfg.InitialRating = DefaultInitialRating
	}
	if cfg.MaxRating <= cfg.MinRating {
		cfg.MaxRating = DefaultMaxRating
	}
	if cfg.KFactor <= 0 {
		cfg.KFactor = DefaultEloKFactor
	}

	n := len(participants)
	if n == 0 {
		return []model.ContestRatingUpdate{}
	}

	sorted := make([]EloParticipant, n)
	copy(sorted, participants)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Rank != sorted[j].Rank {
			return sorted[i].Rank < sorted[j].Rank
		}
		return sorted[i].UserID < sorted[j].UserID
	})

	oldRatings := make([]int, n)
	for i, p := range sorted {
		oldRatings[i] = cfg.NormalizeInitialRating(p.Rating)
	}

	updates := make([]model.ContestRatingUpdate, n)
	if n == 1 {
		p := sorted[0]
		oldR := oldRatings[0]
		maxR := cfg.ClampRating(p.MaxRating)
		if oldR > maxR {
			maxR = oldR
		}
		updates[0] = model.ContestRatingUpdate{
			UserID:    p.UserID,
			Username:  p.Username,
			Rank:      p.Rank,
			OldRating: oldR,
			NewRating: oldR,
			Change:    0,
			MaxRating: maxR,
		}
		return updates
	}

	denom := float64(n - 1)
	for i, p := range sorted {
		var actualSum float64
		var expectedSum float64

		for j, opp := range sorted {
			if i == j {
				continue
			}
			expectedSum += ExpectedScore(oldRatings[i], oldRatings[j])
			switch {
			case p.Rank < opp.Rank:
				actualSum += 1.0
			case p.Rank == opp.Rank:
				actualSum += 0.5
			}
		}

		actualScore := actualSum / denom
		expectedScore := expectedSum / denom
		delta := int(math.Round(cfg.KFactor * (actualScore - expectedScore)))

		newR := cfg.ClampRating(oldRatings[i] + delta)
		maxR := cfg.ClampRating(p.MaxRating)
		if newR > maxR {
			maxR = newR
		}

		updates[i] = model.ContestRatingUpdate{
			UserID:    p.UserID,
			Username:  p.Username,
			Rank:      p.Rank,
			OldRating: oldRatings[i],
			NewRating: newR,
			Change:    newR - oldRatings[i],
			MaxRating: maxR,
		}
	}

	return updates
}

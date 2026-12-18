package service

import (
	"context"
	"testing"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
)

func TestCalculateEloRatings_TwoEqualPlayers(t *testing.T) {
	cfg := DefaultEloConfig()
	updates := CalculateEloRatings([]EloParticipant{
		{UserID: 2, Username: "bob", Rank: 2, Rating: 1500, MaxRating: 1500},
		{UserID: 1, Username: "alice", Rank: 1, Rating: 1500, MaxRating: 1500},
	}, cfg)

	if len(updates) != 2 {
		t.Fatalf("got %d updates, want 2", len(updates))
	}
	if updates[0].Username != "alice" || updates[0].Change != 16 || updates[0].NewRating != 1516 || updates[0].MaxRating != 1516 {
		t.Fatalf("unexpected winner update: %+v", updates[0])
	}
	if updates[1].Username != "bob" || updates[1].Change != -16 || updates[1].NewRating != 1484 || updates[1].MaxRating != 1500 {
		t.Fatalf("unexpected loser update: %+v", updates[1])
	}
}

func TestCalculateEloRatings_TiedRanksAndInitialRating(t *testing.T) {
	cfg := DefaultEloConfig()
	updates := CalculateEloRatings([]EloParticipant{
		{UserID: 1, Username: "u1", Rank: 1, Rating: 0, MaxRating: 0},    // uninitialized -> 1500
		{UserID: 2, Username: "u2", Rank: 1, Rating: -50, MaxRating: 0},  // negative -> 1500
		{UserID: 3, Username: "u3", Rank: 3, Rating: 1500, MaxRating: 1600},
	}, cfg)

	if updates[0].OldRating != 1500 || updates[1].OldRating != 1500 {
		t.Fatalf("expected uninitialized ratings to default to 1500, got %d and %d", updates[0].OldRating, updates[1].OldRating)
	}
	if updates[0].NewRating != updates[1].NewRating || updates[0].Change != updates[1].Change {
		t.Fatalf("tied players with equal rating should get identical updates: %+v vs %+v", updates[0], updates[1])
	}
	if updates[0].Change <= 0 || updates[2].Change >= 0 {
		t.Fatalf("expected tied winners to gain and 3rd place to lose: %+v", updates)
	}
	if updates[2].MaxRating != 1600 {
		t.Fatalf("expected MaxRating to remain 1600, got %d", updates[2].MaxRating)
	}
}

func TestCalculateEloRatings_BoundariesAndSinglePlayer(t *testing.T) {
	cfg := DefaultEloConfig()

	// Single participant -> 0 change
	single := CalculateEloRatings([]EloParticipant{
		{UserID: 1, Username: "solo", Rank: 1, Rating: 1500, MaxRating: 1500},
	}, cfg)
	if len(single) != 1 || single[0].Change != 0 || single[0].NewRating != 1500 {
		t.Fatalf("unexpected single-player update: %+v", single)
	}

	// Lower bound (0) and upper bound (4000)
	bounded := CalculateEloRatings([]EloParticipant{
		{UserID: 1, Username: "top", Rank: 1, Rating: 4000, MaxRating: 4000},
		{UserID: 2, Username: "low", Rank: 2, Rating: 5, MaxRating: 100},
	}, cfg)
	if bounded[0].NewRating > cfg.MaxRating {
		t.Fatalf("rating exceeded MaxRating %d: %d", cfg.MaxRating, bounded[0].NewRating)
	}
	if bounded[1].NewRating < cfg.MinRating {
		t.Fatalf("rating dropped below MinRating %d: %d", cfg.MinRating, bounded[1].NewRating)
	}

	// Force drop below 0 to verify clamping
	lowDrop := CalculateEloRatings([]EloParticipant{
		{UserID: 1, Username: "high", Rank: 1, Rating: 1500, MaxRating: 1500},
		{UserID: 2, Username: "floor", Rank: 2, Rating: 1, MaxRating: 50},
	}, cfg)
	if lowDrop[1].NewRating < 0 {
		t.Fatalf("expected rating clamped >= 0, got %d", lowDrop[1].NewRating)
	}
}

func TestCalculateEloRatings_ConsistencyZeroSum(t *testing.T) {
	cfg := DefaultEloConfig()
	updates := CalculateEloRatings([]EloParticipant{
		{UserID: 1, Username: "p1", Rank: 1, Rating: 1800, MaxRating: 1850},
		{UserID: 2, Username: "p2", Rank: 2, Rating: 1650, MaxRating: 1700},
		{UserID: 3, Username: "p3", Rank: 3, Rating: 1500, MaxRating: 1500},
		{UserID: 4, Username: "p4", Rank: 4, Rating: 1400, MaxRating: 1450},
	}, cfg)

	sum := 0
	for _, u := range updates {
		sum += u.Change
	}
	if sum < -2 || sum > 2 {
		t.Fatalf("expected near-zero-sum rating changes (within rounding), got sum=%d (%+v)", sum, updates)
	}
}

type fakeRatingStore struct {
	snap    *repository.ContestRatingSnapshot
	applied *model.ContestRatingResult
	rated   bool
}

func (f *fakeRatingStore) ApplyContestRatingsTx(
	_ context.Context,
	_ string,
	computeFn func(*repository.ContestRatingSnapshot) ([]model.ContestRatingUpdate, error),
) (*model.ContestRatingResult, error) {
	if f.rated {
		return nil, repository.ErrContestAlreadyRated
	}
	updates, err := computeFn(f.snap)
	if err != nil {
		return nil, err
	}
	f.rated = true
	f.applied = &model.ContestRatingResult{
		ContestID:   f.snap.ContestID,
		ContestCode: f.snap.ContestCode,
		ContestName: f.snap.ContestName,
		Updates:     updates,
	}
	return f.applied, nil
}

func (f *fakeRatingStore) GetContestRatings(_ context.Context, _ string) (*model.ContestRatingResult, error) {
	if f.applied == nil {
		return &model.ContestRatingResult{
			ContestID:   f.snap.ContestID,
			ContestCode: f.snap.ContestCode,
			ContestName: f.snap.ContestName,
			Updates:     []model.ContestRatingUpdate{},
		}, nil
	}
	return f.applied, nil
}

type fakeStandingsRecalculator struct {
	called bool
}

func (f *fakeStandingsRecalculator) RecalculateAndBroadcast(_ context.Context, _ string, _ *int64) (*model.ContestStandingsResponse, error) {
	f.called = true
	return &model.ContestStandingsResponse{}, nil
}

func TestContestRatingService_FinalizeAndHistory(t *testing.T) {
	store := &fakeRatingStore{
		snap: &repository.ContestRatingSnapshot{
			ContestID:   1,
			ContestCode: "DEMO-CF-001",
			ContestName: "Alpha Round #1",
			IsRated:     true,
			Participants: []repository.ContestRatingParticipant{
				{UserID: 1, Username: "alice", Rank: 1, Rating: 1500, MaxRating: 1500},
				{UserID: 2, Username: "bob", Rank: 2, Rating: 1500, MaxRating: 1500},
			},
		},
	}
	recalc := &fakeStandingsRecalculator{}
	svc := NewContestRatingService(store, recalc)

	res, err := svc.FinalizeContestRatings(context.Background(), "DEMO-CF-001")
	if err != nil {
		t.Fatalf("FinalizeContestRatings failed: %v", err)
	}
	if !recalc.called {
		t.Fatalf("expected standings recalculator to be called before rating calculation")
	}
	if len(res.Updates) != 2 || res.Updates[0].NewRating != 1516 || res.Updates[1].NewRating != 1484 {
		t.Fatalf("unexpected rating result: %+v", res)
	}

	// Second call must fail with ErrContestAlreadyRated
	if _, err := svc.FinalizeContestRatings(context.Background(), "DEMO-CF-001"); err != repository.ErrContestAlreadyRated {
		t.Fatalf("expected ErrContestAlreadyRated on second finalize, got %v", err)
	}

	// Stored history should match applied ratings
	hist, err := svc.GetContestRatings(context.Background(), "DEMO-CF-001")
	if err != nil {
		t.Fatalf("GetContestRatings failed: %v", err)
	}
	if len(hist.Updates) != 2 {
		t.Fatalf("expected 2 stored rating history entries, got %d", len(hist.Updates))
	}
}

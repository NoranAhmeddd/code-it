package service

import (
	"context"
	"testing"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

func TestComputeAcceptanceRate(t *testing.T) {
	if got := ComputeAcceptanceRate(0, 0); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
	if got := ComputeAcceptanceRate(3, 4); got != 75 {
		t.Fatalf("got %v, want 75", got)
	}
	if got := ComputeAcceptanceRate(1, 3); got != 33.33 {
		t.Fatalf("got %v, want 33.33", got)
	}
}

func TestComputeVerdictStats(t *testing.T) {
	stats := ComputeVerdictStats(map[string]int{
		"AC":  6,
		"WA":  3,
		"TLE": 1,
	})
	if len(stats) != 3 {
		t.Fatalf("got %d stats, want 3", len(stats))
	}
	if stats[0].Verdict != "AC" || stats[0].Count != 6 || stats[0].Percentage != 60 {
		t.Fatalf("unexpected first verdict stat: %+v", stats[0])
	}
	if stats[1].Verdict != "WA" || stats[1].Count != 3 || stats[1].Percentage != 30 {
		t.Fatalf("unexpected second verdict stat: %+v", stats[1])
	}
}

func TestComputeActivityStreaks(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	days := []model.DailyActivityItem{
		{Date: "2026-12-01", SubmissionCount: 2},
		{Date: "2026-12-02", SubmissionCount: 1},
		{Date: "2026-12-03", SubmissionCount: 3},
		{Date: "2026-12-04", SubmissionCount: 1},
		{Date: "2026-12-09", SubmissionCount: 2},
		{Date: "2026-12-10", SubmissionCount: 1},
		{Date: "2026-12-11", SubmissionCount: 4},
	}

	active, cur, maxS := ComputeActivityStreaks(days, now)
	if active != 7 || cur != 3 || maxS != 4 {
		t.Fatalf("got active=%d cur=%d max=%d, want 7, 3, 4", active, cur, maxS)
	}

	// If no activity today or yesterday, current streak resets to 0
	oldDays := []model.DailyActivityItem{
		{Date: "2026-12-01", SubmissionCount: 2},
		{Date: "2026-12-02", SubmissionCount: 1},
	}
	active, cur, maxS = ComputeActivityStreaks(oldDays, now)
	if active != 2 || cur != 0 || maxS != 2 {
		t.Fatalf("got active=%d cur=%d max=%d, want 2, 0, 2", active, cur, maxS)
	}
}

type fakeStatsStore struct {
	stats    *model.UserStatsResponse
	activity *model.UserActivityResponse
}

func (f *fakeStatsStore) GetUserStats(_ context.Context, _ string) (*model.UserStatsResponse, error) {
	cp := *f.stats
	return &cp, nil
}

func (f *fakeStatsStore) GetUserActivity(_ context.Context, _ string, days int) (*model.UserActivityResponse, error) {
	cp := *f.activity
	cp.Days = days
	return &cp, nil
}

func TestStatsService_GetUserStatsAndActivity(t *testing.T) {
	today := time.Now().UTC().Format("2006-01-02")
	yesterday := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")

	store := &fakeStatsStore{
		stats: &model.UserStatsResponse{
			UserID:              4,
			Username:            "ahmed_cp",
			TotalSubmissions:    10,
			AcceptedSubmissions: 7,
			ProblemsSolved:      5,
			DailyActivity: []model.DailyActivityItem{
				{Date: yesterday, SubmissionCount: 3, AcceptedCount: 2, ProblemsSolved: 2},
				{Date: today, SubmissionCount: 7, AcceptedCount: 5, ProblemsSolved: 3},
			},
		},
		activity: &model.UserActivityResponse{
			UserID:              4,
			Username:            "ahmed_cp",
			TotalSubmissions:    10,
			AcceptedSubmissions: 7,
			ProblemsSolved:      5,
			DailyActivity: []model.DailyActivityItem{
				{Date: yesterday, SubmissionCount: 3, AcceptedCount: 2, ProblemsSolved: 2},
				{Date: today, SubmissionCount: 7, AcceptedCount: 5, ProblemsSolved: 3},
			},
		},
	}

	svc := NewStatsService(store)

	stats, err := svc.GetUserStats(context.Background(), "ahmed_cp")
	if err != nil {
		t.Fatalf("GetUserStats failed: %v", err)
	}
	if stats.AcceptanceRate != 70 || stats.ActiveDays != 2 || stats.CurrentStreak != 2 || stats.MaxStreak != 2 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	act, err := svc.GetUserActivity(context.Background(), "ahmed_cp", 30)
	if err != nil {
		t.Fatalf("GetUserActivity failed: %v", err)
	}
	if act.Days != 30 || act.ActiveDays != 2 || act.CurrentStreak != 2 {
		t.Fatalf("unexpected activity: %+v", act)
	}
}

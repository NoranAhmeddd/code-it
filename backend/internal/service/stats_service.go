package service

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
)

// StatsStore abstracts database queries required for user statistics and activity history.
type StatsStore interface {
	GetUserStats(ctx context.Context, username string) (*model.UserStatsResponse, error)
	GetUserActivity(ctx context.Context, username string, days int) (*model.UserActivityResponse, error)
}

// StatsService provides user statistics and activity tracking for profiles and dashboards.
type StatsService struct {
	store StatsStore
}

func NewStatsService(store StatsStore) *StatsService {
	return &StatsService{store: store}
}

// GetUserStats retrieves aggregated statistics for the given username.
func (s *StatsService) GetUserStats(ctx context.Context, username string) (*model.UserStatsResponse, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	stats, err := s.store.GetUserStats(ctx, strings.TrimSpace(username))
	if err != nil {
		return nil, err
	}
	stats.AcceptanceRate = ComputeAcceptanceRate(stats.AcceptedSubmissions, stats.TotalSubmissions)
	active, cur, maxS := ComputeActivityStreaks(stats.DailyActivity, time.Now().UTC())
	stats.ActiveDays = active
	stats.CurrentStreak = cur
	stats.MaxStreak = maxS
	return stats, nil
}

// GetUserActivity retrieves daily activity history, streaks, and recent submissions.
func (s *StatsService) GetUserActivity(ctx context.Context, username string, days int) (*model.UserActivityResponse, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	if days <= 0 {
		days = 365
	}
	if days > 3650 {
		days = 3650
	}
	act, err := s.store.GetUserActivity(ctx, strings.TrimSpace(username), days)
	if err != nil {
		return nil, err
	}
	active, cur, maxS := ComputeActivityStreaks(act.DailyActivity, time.Now().UTC())
	act.ActiveDays = active
	act.CurrentStreak = cur
	act.MaxStreak = maxS
	return act, nil
}

// ComputeAcceptanceRate returns the percentage of accepted submissions rounded to 2 decimals.
func ComputeAcceptanceRate(accepted, total int) float64 {
	if total <= 0 || accepted <= 0 {
		return 0
	}
	rate := (float64(accepted) / float64(total)) * 100.0
	return math.Round(rate*100) / 100
}

// ComputeVerdictStats converts a verdict->count map into a sorted slice with percentages.
func ComputeVerdictStats(counts map[string]int) []model.VerdictStat {
	total := 0
	for _, c := range counts {
		if c > 0 {
			total += c
		}
	}
	stats := make([]model.VerdictStat, 0, len(counts))
	for verdict, count := range counts {
		if count <= 0 {
			continue
		}
		pct := 0.0
		if total > 0 {
			pct = math.Round((float64(count)/float64(total))*10000) / 100
		}
		stats = append(stats, model.VerdictStat{
			Verdict:    strings.ToUpper(strings.TrimSpace(verdict)),
			Count:      count,
			Percentage: pct,
		})
	}
	sort.Slice(stats, func(i, j int) bool {
		if stats[i].Count != stats[j].Count {
			return stats[i].Count > stats[j].Count
		}
		return stats[i].Verdict < stats[j].Verdict
	})
	return stats
}

// ComputeActivityStreaks calculates total active days, current streak, and max streak
// from daily activity items relative to now (UTC).
func ComputeActivityStreaks(days []model.DailyActivityItem, now time.Time) (activeDays, currentStreak, maxStreak int) {
	activeDates := make(map[string]struct{}, len(days))
	for _, d := range days {
		if d.SubmissionCount > 0 || d.AcceptedCount > 0 || d.ProblemsSolved > 0 {
			activeDates[d.Date] = struct{}{}
		}
	}

	activeDays = len(activeDates)
	if activeDays == 0 {
		return 0, 0, 0
	}

	sortedDates := make([]time.Time, 0, activeDays)
	for dateStr := range activeDates {
		t, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			continue
		}
		sortedDates = append(sortedDates, t)
	}
	sort.Slice(sortedDates, func(i, j int) bool {
		return sortedDates[i].Before(sortedDates[j])
	})

	run := 0
	var prev time.Time
	for i, d := range sortedDates {
		if i == 0 || d.Sub(prev) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		if run > maxStreak {
			maxStreak = run
		}
		prev = d
	}

	today := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	yesterday := today.AddDate(0, 0, -1)

	cursor := today
	if _, ok := activeDates[today.Format("2006-01-02")]; !ok {
		if _, okY := activeDates[yesterday.Format("2006-01-02")]; okY {
			cursor = yesterday
		} else {
			return activeDays, 0, maxStreak
		}
	}

	for {
		if _, ok := activeDates[cursor.Format("2006-01-02")]; !ok {
			break
		}
		currentStreak++
		cursor = cursor.AddDate(0, 0, -1)
	}

	return activeDays, currentStreak, maxStreak
}

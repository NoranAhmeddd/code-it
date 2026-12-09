package repository

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

func TestBuildProblemsQuery(t *testing.T) {
	t.Run("default query filters approved problems and paginates", func(t *testing.T) {
		selectSQL, countSQL, args, err := buildProblemsQuery(model.ProblemQueryParams{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(selectSQL, "p.status = 'approved'") {
			t.Fatalf("expected approved status predicate in SQL:\n%s", selectSQL)
		}
		if !strings.Contains(selectSQL, "ORDER BY p.problem_code ASC, p.problem_id ASC") {
			t.Fatalf("expected default problem_code ASC ordering in SQL:\n%s", selectSQL)
		}
		if !strings.Contains(selectSQL, "OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY") {
			t.Fatalf("expected OFFSET/FETCH with @p1/@p2 in SQL:\n%s", selectSQL)
		}
		if !strings.Contains(countSQL, "SELECT COUNT(*)") {
			t.Fatalf("expected count SQL, got:\n%s", countSQL)
		}
		if len(args) != 2 || args[0] != 0 || args[1] != 20 {
			t.Fatalf("expected pagination args [0, 20], got %#v", args)
		}
	})

	t.Run("full filters tags user_status and sorting bind positional args sequentially", func(t *testing.T) {
		minR := 1200
		maxR := 1800
		selectSQL, _, args, err := buildProblemsQuery(model.ProblemQueryParams{
			Page:       2,
			Limit:      10,
			Search:     "100%_test",
			Difficulty: "medium",
			MinRating:  &minR,
			MaxRating:  &maxR,
			Tags:       []string{"Math", "Dynamic Programming", "math"},
			Division:   "Division 2",
			Username:   "ahmed_cp",
			UserStatus: "solved",
			Sort:       "acceptance",
			Order:      "desc",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// Expect args: search, minR, maxR, div, "Math", "Dynamic Programming", viewerUsername, offset(10), limit(10) = 9 args
		if len(args) != 9 {
			t.Fatalf("expected 9 args, got %d: %#v", len(args), args)
		}
		if args[0] != `%100\%\_test%` {
			t.Fatalf("expected escaped LIKE arg, got %#v", args[0])
		}
		if args[7] != 10 || args[8] != 10 {
			t.Fatalf("expected offset=10 limit=10, got %v, %v", args[7], args[8])
		}
		if !strings.Contains(selectSQL, "upp.is_solved = 1") {
			t.Fatalf("expected solved predicate in SQL:\n%s", selectSQL)
		}
		if !strings.Contains(selectSQL, "OFFSET @p8 ROWS FETCH NEXT @p9 ROWS ONLY") {
			t.Fatalf("expected @p8/@p9 pagination params in SQL:\n%s", selectSQL)
		}
	})

	t.Run("rejects invalid filters", func(t *testing.T) {
		cases := []model.ProblemQueryParams{
			{Difficulty: "impossible"},
			{Status: "deleted"},
			{UserStatus: "solved"}, // missing username
			{Sort: "drop_table"},
			{Order: "sideways"},
		}
		for _, tc := range cases {
			if _, _, _, err := buildProblemsQuery(tc); err == nil {
				t.Fatalf("expected error for params %+v", tc)
			}
		}
	})
}

func TestBuildLeaderboardQueryAndRankTitles(t *testing.T) {
	t.Run("default query preserves global DENSE_RANK and latest rating change", func(t *testing.T) {
		selectSQL, _, args, err := buildLeaderboardQuery(model.LeaderboardQueryParams{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(selectSQL, "WHERE u.is_active = 1") {
			t.Fatalf("expected active users filter in CTE:\n%s", selectSQL)
		}
		if !strings.Contains(selectSQL, "DENSE_RANK() OVER (ORDER BY u.rating DESC)") {
			t.Fatalf("expected DENSE_RANK in CTE:\n%s", selectSQL)
		}
		if !strings.Contains(selectSQL, "(urh.new_rating - urh.old_rating) AS rating_change") {
			t.Fatalf("expected OUTER APPLY rating_change lookup:\n%s", selectSQL)
		}
		if len(args) != 2 || args[0] != 0 || args[1] != 20 {
			t.Fatalf("expected pagination args [0, 20], got %#v", args)
		}
	})

	t.Run("filters and custom sorting bind params cleanly", func(t *testing.T) {
		minR := 1400
		selectSQL, _, args, err := buildLeaderboardQuery(model.LeaderboardQueryParams{
			Page:      3,
			Limit:     5,
			Search:    "ahmed",
			Country:   "eg",
			MinRating: &minR,
			RankTier:  "expert",
			Sort:      "rating_change",
			Order:     "desc",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// search, country, minR, tierMin(1600), tierMax(1899), offset(10), limit(5)
		if len(args) != 7 {
			t.Fatalf("expected 7 args, got %d: %#v", len(args), args)
		}
		if args[5] != 10 || args[6] != 5 {
			t.Fatalf("expected offset=10 limit=5, got %v, %v", args[5], args[6])
		}
		if !strings.Contains(selectSQL, "ORDER BY ISNULL(ru.last_rating_change, 0) DESC") {
			t.Fatalf("expected rating_change DESC order:\n%s", selectSQL)
		}
	})

	t.Run("rank titles match thresholds", func(t *testing.T) {
		cases := map[int]string{
			800:  "Newbie",
			1200: "Pupil",
			1400: "Specialist",
			1600: "Expert",
			1900: "Candidate Master",
			2100: "Master",
			2300: "International Master",
			2400: "Grandmaster",
			2600: "International Grandmaster",
			3100: "Legendary Grandmaster",
		}
		for rating, want := range cases {
			if got := RatingRankTitle(rating); got != want {
				t.Fatalf("RatingRankTitle(%d) = %q, want %q", rating, got, want)
			}
		}
	})
}

func TestRepositoryNilDBGuards(t *testing.T) {
	ctx := context.Background()
	pRepo := NewProblemRepository(nil)
	if _, err := pRepo.GetProblems(ctx, model.ProblemQueryParams{}); !errors.Is(err, ErrNilDB) {
		t.Fatalf("GetProblems nil db: got %v, want ErrNilDB", err)
	}
	if _, err := pRepo.GetAllProblems(ctx); !errors.Is(err, ErrNilDB) {
		t.Fatalf("GetAllProblems nil db: got %v, want ErrNilDB", err)
	}
	if _, err := pRepo.GetProblemByIdentifier(ctx, "DEMO001"); !errors.Is(err, ErrNilDB) {
		t.Fatalf("GetProblemByIdentifier nil db: got %v, want ErrNilDB", err)
	}
	if _, err := pRepo.GetAllTags(ctx); !errors.Is(err, ErrNilDB) {
		t.Fatalf("GetAllTags nil db: got %v, want ErrNilDB", err)
	}

	uRepo := NewUserRepository(nil)
	if _, err := uRepo.GetLeaderboard(ctx, model.LeaderboardQueryParams{}); !errors.Is(err, ErrNilDB) {
		t.Fatalf("GetLeaderboard nil db: got %v, want ErrNilDB", err)
	}
	if _, err := uRepo.GetUserRatingHistory(ctx, "ahmed_cp"); !errors.Is(err, ErrNilDB) {
		t.Fatalf("GetUserRatingHistory nil db: got %v, want ErrNilDB", err)
	}
}

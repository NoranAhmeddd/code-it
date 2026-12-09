package service

import (
	"testing"
	"time"
)

func intPtr(v int) *int { return &v }

func TestComputeContestStandingsICPC(t *testing.T) {
	start := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	contest := ScoringContest{
		ContestID:       1,
		ContestCode:     "ICPC-1",
		ScoringType:     ScoringTypeICPC,
		StartTime:       start,
		DurationMinutes: 120,
	}
	problems := []ScoringProblem{
		{ProblemID: 101, Label: "A", DisplayOrder: 1, MaxScore: intPtr(500)},
		{ProblemID: 102, Label: "B", DisplayOrder: 2, MaxScore: intPtr(1000)},
		{ProblemID: 103, Label: "C", DisplayOrder: 3, MaxScore: intPtr(1500)},
	}
	participants := []ScoringParticipant{
		{UserID: 1, Username: "alice", Rating: 1800},
		{UserID: 2, Username: "bob", Rating: 1700},
		{UserID: 3, Username: "carol", Rating: 1600},
	}

	submissions := []ScoringSubmission{
		// Alice: WA on A, CE on A (ignored for penalty), AC on A at +15m => penalty 15 + 20 = 35
		// Subsequent WA on A after AC must be ignored.
		{SubmissionID: 1, UserID: 1, ProblemID: 101, Verdict: "WA", SubmittedAt: start.Add(5 * time.Minute)},
		{SubmissionID: 2, UserID: 1, ProblemID: 101, Verdict: "CE", SubmittedAt: start.Add(10 * time.Minute)},
		{SubmissionID: 3, UserID: 1, ProblemID: 101, Verdict: "AC", SubmittedAt: start.Add(15 * time.Minute)},
		{SubmissionID: 4, UserID: 1, ProblemID: 101, Verdict: "WA", SubmittedAt: start.Add(20 * time.Minute)},
		// Alice fails C without solving -> 0 penalty added for C
		{SubmissionID: 5, UserID: 1, ProblemID: 103, Verdict: "TLE", SubmittedAt: start.Add(30 * time.Minute)},
		// Pending queue on B does not add penalty or attempts
		{SubmissionID: 6, UserID: 1, ProblemID: 102, Verdict: "QUEUE", SubmittedAt: start.Add(40 * time.Minute)},

		// Bob: AC on A at +35m (no wrong attempts => penalty 35), ties Alice!
		{SubmissionID: 7, UserID: 2, ProblemID: 101, Verdict: "AC", SubmittedAt: start.Add(35 * time.Minute)},

		// Carol: AC on A at +45m => penalty 45
		{SubmissionID: 8, UserID: 3, ProblemID: 101, Verdict: "AC", SubmittedAt: start.Add(45 * time.Minute)},
	}

	standings, scores := ComputeContestStandings(contest, problems, participants, submissions, DefaultScoringRules())

	if len(standings) != 3 || len(scores) != 3 {
		t.Fatalf("expected 3 standings rows, got %d / %d", len(standings), len(scores))
	}

	// Alice and Bob tie for Rank 1; Carol gets Rank 3.
	if standings[0].Username != "alice" || standings[0].Rank != 1 || standings[0].Penalty != 35 || standings[0].Solved != 1 || standings[0].TotalScore != 500 {
		t.Fatalf("unexpected rank 1 row: %+v", standings[0])
	}
	if standings[1].Username != "bob" || standings[1].Rank != 1 || standings[1].Penalty != 35 {
		t.Fatalf("unexpected tied rank 1 row: %+v", standings[1])
	}
	if standings[2].Username != "carol" || standings[2].Rank != 3 || standings[2].Penalty != 45 {
		t.Fatalf("unexpected rank 3 row: %+v", standings[2])
	}

	aliceCellA := standings[0].ProblemResults["A"]
	if !aliceCellA.Solved || aliceCellA.WrongAttempts != 1 || aliceCellA.Attempts != 3 || aliceCellA.Time != "0:15" {
		t.Fatalf("unexpected alice cell A: %+v", aliceCellA)
	}
	aliceCellB := standings[0].ProblemResults["B"]
	if aliceCellB.Verdict != "QUEUE" || aliceCellB.Attempts != 0 {
		t.Fatalf("expected pending QUEUE cell without attempts, got %+v", aliceCellB)
	}
	aliceCellC := standings[0].ProblemResults["C"]
	if aliceCellC.Solved || aliceCellC.WrongAttempts != 1 || aliceCellC.Penalty != 0 {
		t.Fatalf("unexpected unsolved cell C: %+v", aliceCellC)
	}
}

func TestComputeContestStandingsCodeforces(t *testing.T) {
	start := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	contest := ScoringContest{
		ContestID:       2,
		ContestCode:     "CF-1",
		ScoringType:     ScoringTypeCodeforces,
		StartTime:       start,
		DurationMinutes: 100,
	}
	problems := []ScoringProblem{
		{ProblemID: 201, Label: "A", DisplayOrder: 1, MaxScore: intPtr(1000)},
	}
	participants := []ScoringParticipant{
		{UserID: 1, Username: "alice"},
		{UserID: 2, Username: "bob"},
	}

	submissions := []ScoringSubmission{
		// Alice: 1 WA then AC at 20m: decay = 1000*20/(2*100)=100; wrong=50 => 850 pts
		{SubmissionID: 1, UserID: 1, ProblemID: 201, Verdict: "WA", SubmittedAt: start.Add(5 * time.Minute)},
		{SubmissionID: 2, UserID: 1, ProblemID: 201, Verdict: "AC", SubmittedAt: start.Add(20 * time.Minute)},
		// Bob: AC at 10m (decay=50 -> 950), then resubmits AC at 50m (decay=250 -> 750)
		{SubmissionID: 3, UserID: 2, ProblemID: 201, Verdict: "AC", SubmittedAt: start.Add(10 * time.Minute)},
		{SubmissionID: 4, UserID: 2, ProblemID: 201, Verdict: "AC", SubmittedAt: start.Add(50 * time.Minute)},
	}

	standings, _ := ComputeContestStandings(contest, problems, participants, submissions, DefaultScoringRules())
	if standings[0].Username != "alice" || standings[0].TotalScore != 850 {
		t.Fatalf("expected alice rank 1 with 850 pts, got %+v", standings[0])
	}
	if standings[1].Username != "bob" || standings[1].TotalScore != 750 {
		t.Fatalf("expected bob rank 2 with 750 pts after resubmission, got %+v", standings[1])
	}
}

func TestComputeContestStandingsIOI(t *testing.T) {
	start := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	contest := ScoringContest{
		ContestID:       3,
		ContestCode:     "IOI-1",
		ScoringType:     ScoringTypeIOI,
		StartTime:       start,
		DurationMinutes: 180,
	}
	problems := []ScoringProblem{
		{ProblemID: 301, Label: "A", DisplayOrder: 1, MaxScore: intPtr(100)},
		{ProblemID: 302, Label: "B", DisplayOrder: 2, MaxScore: intPtr(200)},
	}
	participants := []ScoringParticipant{
		{UserID: 1, Username: "salma"},
		{UserID: 2, Username: "karim"},
	}

	submissions := []ScoringSubmission{
		// Salma: 60% partial on A, then 30% later -> keeps max 60! Plus AC on B -> total 260
		{SubmissionID: 1, UserID: 1, ProblemID: 301, Verdict: "WA", PassedTestCases: 3, TotalTestCases: 5, SubmittedAt: start.Add(10 * time.Minute)},
		{SubmissionID: 2, UserID: 1, ProblemID: 301, Verdict: "TLE", PassedTestCases: 3, TotalTestCases: 10, SubmittedAt: start.Add(20 * time.Minute)},
		{SubmissionID: 3, UserID: 1, ProblemID: 302, Verdict: "AC", PassedTestCases: 4, TotalTestCases: 4, SubmittedAt: start.Add(25 * time.Minute)},
		// Karim: 50% on B -> 100 pts
		{SubmissionID: 4, UserID: 2, ProblemID: 302, Verdict: "WA", PassedTestCases: 2, TotalTestCases: 4, SubmittedAt: start.Add(15 * time.Minute)},
	}

	standings, _ := ComputeContestStandings(contest, problems, participants, submissions, DefaultScoringRules())
	if standings[0].Username != "salma" || standings[0].TotalScore != 260 || standings[0].Solved != 1 {
		t.Fatalf("expected salma rank 1 score 260 solved 1, got %+v", standings[0])
	}
	if standings[1].Username != "karim" || standings[1].TotalScore != 100 || standings[1].Solved != 0 {
		t.Fatalf("expected karim rank 2 score 100 solved 0, got %+v", standings[1])
	}
}

package service

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/ws"
)

type memoryContestAndSubStore struct {
	mu           sync.Mutex
	contest      repository.ContestScoringMeta
	problems     []repository.ContestScoringProblem
	participants []repository.ContestScoringParticipant
	submissions  []repository.ContestScoringSubmission
	persisted    map[int64]repository.ParticipantScoreUpdate
}

func newMemoryStore() *memoryContestAndSubStore {
	maxA := 500
	maxB := 1000
	return &memoryContestAndSubStore{
		contest: repository.ContestScoringMeta{
			ContestID:       1,
			ContestCode:     "LIVE-1",
			ContestName:     "Live Test Contest",
			ScoringType:     ScoringTypeICPC,
			StartTime:       time.Now().UTC().Add(-30 * time.Minute),
			DurationMinutes: 120,
		},
		problems: []repository.ContestScoringProblem{
			{ProblemID: 10, Label: "A", DisplayOrder: 1, MaxScore: &maxA},
			{ProblemID: 20, Label: "B", DisplayOrder: 2, MaxScore: &maxB},
		},
		participants: []repository.ContestScoringParticipant{
			{UserID: 1, Username: "user1", Rating: 1500},
			{UserID: 2, Username: "user2", Rating: 1600},
			{UserID: 3, Username: "user3", Rating: 1700},
			{UserID: 4, Username: "user4", Rating: 1800},
		},
		persisted: make(map[int64]repository.ParticipantScoreUpdate),
	}
}

func (m *memoryContestAndSubStore) ResolveContestMeta(_ context.Context, _ string) (*repository.ContestScoringMeta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := m.contest
	return &cp, nil
}

func (m *memoryContestAndSubStore) LoadContestSnapshot(_ context.Context, _ string) (*repository.ContestScoringSnapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshotLocked(), nil
}

func (m *memoryContestAndSubStore) snapshotLocked() *repository.ContestScoringSnapshot {
	probs := append([]repository.ContestScoringProblem(nil), m.problems...)
	parts := append([]repository.ContestScoringParticipant(nil), m.participants...)
	subs := append([]repository.ContestScoringSubmission(nil), m.submissions...)
	return &repository.ContestScoringSnapshot{
		Contest:      m.contest,
		Problems:     probs,
		Participants: parts,
		Submissions:  subs,
	}
}

func (m *memoryContestAndSubStore) RecalculateStandingsTx(
	_ context.Context,
	_ int64,
	computeFn func(*repository.ContestScoringSnapshot) ([]model.ContestStandingRow, []repository.ParticipantScoreUpdate),
) (*repository.ContestScoringMeta, []model.ContestStandingRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	snap := m.snapshotLocked()
	standings, updates := computeFn(snap)
	for _, u := range updates {
		m.persisted[u.UserID] = u
	}
	cp := m.contest
	return &cp, standings, nil
}

func (m *memoryContestAndSubStore) CreateSubmission(_ context.Context, req model.CreateSubmissionRequest) (*model.Submission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := int64(len(m.submissions) + 1)
	cid := m.contest.ContestID
	return &model.Submission{
		SubmissionID: id,
		Username:     req.Username,
		ProblemCode:  req.ProblemCode,
		ContestID:    &cid,
		Verdict:      "QUEUE",
	}, nil
}

func (m *memoryContestAndSubStore) RecordJudgedSubmission(_ context.Context, submissionID int64, req model.JudgeSubmissionRequest) (*model.Submission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	found := false
	var matched repository.ContestScoringSubmission
	for i := range m.submissions {
		if m.submissions[i].SubmissionID == submissionID {
			m.submissions[i].Verdict = req.Verdict
			m.submissions[i].PassedTestCases = req.PassedTestCases
			m.submissions[i].TotalTestCases = req.TotalTestCases
			matched = m.submissions[i]
			found = true
			break
		}
	}
	if !found {
		return nil, repository.ErrNotFound
	}
	cid := m.contest.ContestID
	return &model.Submission{
		SubmissionID:    matched.SubmissionID,
		UserID:          matched.UserID,
		ProblemID:       matched.ProblemID,
		ContestID:       &cid,
		Verdict:         matched.Verdict,
		PassedTestCases: matched.PassedTestCases,
		TotalTestCases:  matched.TotalTestCases,
	}, nil
}

func TestSimultaneousSubmissionsRemainConsistentWithStoredScores(t *testing.T) {
	store := newMemoryStore()
	hub := ws.NewStandingsHub()
	svc := NewContestStandingsService(store, store, hub)

	const totalSubmissions = 20
	for i := 1; i <= totalSubmissions; i++ {
		uid := int64((i-1)%4 + 1)
		pid := int64(10)
		if i > 8 {
			pid = 20
		}
		store.submissions = append(store.submissions, repository.ContestScoringSubmission{
			SubmissionID:    int64(i),
			UserID:          uid,
			ProblemID:       pid,
			Verdict:         "QUEUE",
			PassedTestCases: 0,
			TotalTestCases:  5,
			SubmittedAt:     store.contest.StartTime.Add(time.Duration(i) * time.Minute),
		})
	}

	ctx := context.Background()
	var wg sync.WaitGroup
	errs := make(chan error, totalSubmissions)

	for i := 1; i <= totalSubmissions; i++ {
		wg.Add(1)
		go func(subID int64) {
			defer wg.Done()
			verdict := "WA"
			passed := 1
			if subID%2 == 0 {
				verdict = "AC"
				passed = 5
			}
			_, err := svc.JudgeSubmission(ctx, subID, model.JudgeSubmissionRequest{
				Verdict:         verdict,
				PassedTestCases: passed,
				TotalTestCases:  5,
			})
			if err != nil {
				errs <- fmt.Errorf("sub %d: %w", subID, err)
			}
		}(int64(i))
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Fatal(err)
	}

	finalStandings, err := svc.GetStandings(ctx, "LIVE-1")
	if err != nil {
		t.Fatalf("GetStandings failed: %v", err)
	}
	if finalStandings.Sequence != totalSubmissions {
		t.Fatalf("expected sequence %d, got %d", totalSubmissions, finalStandings.Sequence)
	}

	// Stored persisted participant scores must exactly equal the final computed standings.
	store.mu.Lock()
	defer store.mu.Unlock()
	for _, row := range finalStandings.Standings {
		stored, ok := store.persisted[row.UserID]
		if !ok {
			t.Fatalf("missing persisted score for user %d", row.UserID)
		}
		if stored.ProblemsSolved != row.Solved || stored.TotalScore != row.TotalScore || stored.Penalty != row.Penalty || stored.FinalRank != row.Rank {
			t.Fatalf("stored score mismatch for user %s: stored=%+v row=%+v", row.Username, stored, row)
		}
	}
}

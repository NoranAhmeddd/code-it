package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/ws"
)

var (
	ErrInvalidVerdict = errors.New("invalid submission verdict")
)

// ContestStandingsStore abstracts DB operations required by ContestStandingsService.
type ContestStandingsStore interface {
	ResolveContestMeta(ctx context.Context, idOrCode string) (*repository.ContestScoringMeta, error)
	LoadContestSnapshot(ctx context.Context, idOrCode string) (*repository.ContestScoringSnapshot, error)
	RecalculateStandingsTx(
		ctx context.Context,
		contestID int64,
		computeFn func(*repository.ContestScoringSnapshot) ([]model.ContestStandingRow, []repository.ParticipantScoreUpdate),
	) (*repository.ContestScoringMeta, []model.ContestStandingRow, error)
}

// SubmissionJudgeStore abstracts submission persistence and judging updates.
type SubmissionJudgeStore interface {
	CreateSubmission(ctx context.Context, req model.CreateSubmissionRequest) (*model.Submission, error)
	RecordJudgedSubmission(ctx context.Context, submissionID int64, req model.JudgeSubmissionRequest) (*model.Submission, error)
}

// ContestStandingsService coordinates rule-based scoring, persisted standings consistency,
// simultaneous submission serialization, and live WebSocket room broadcasts.
type ContestStandingsService struct {
	contests    ContestStandingsStore
	submissions SubmissionJudgeStore
	hub         *ws.StandingsHub
	rules       ScoringRules

	locksMu      sync.Mutex
	contestLocks map[int64]*sync.Mutex

	seqMu     sync.Mutex
	sequences map[int64]int64
}

// NewContestStandingsService constructs a ContestStandingsService with default competitive scoring rules.
func NewContestStandingsService(
	contests ContestStandingsStore,
	submissions SubmissionJudgeStore,
	hub *ws.StandingsHub,
) *ContestStandingsService {
	return &ContestStandingsService{
		contests:     contests,
		submissions:  submissions,
		hub:          hub,
		rules:        DefaultScoringRules(),
		contestLocks: make(map[int64]*sync.Mutex),
		sequences:    make(map[int64]int64),
	}
}

// RoomKey returns the canonical WebSocket room identifier for a contest.
func RoomKey(contestID int64) string {
	return fmt.Sprintf("contest:%d", contestID)
}

func (s *ContestStandingsService) contestLock(contestID int64) *sync.Mutex {
	s.locksMu.Lock()
	defer s.locksMu.Unlock()
	mu, ok := s.contestLocks[contestID]
	if !ok {
		mu = &sync.Mutex{}
		s.contestLocks[contestID] = mu
	}
	return mu
}

func (s *ContestStandingsService) nextSequence(contestID int64) int64 {
	s.seqMu.Lock()
	defer s.seqMu.Unlock()
	s.sequences[contestID]++
	return s.sequences[contestID]
}

func (s *ContestStandingsService) currentSequence(contestID int64) int64 {
	s.seqMu.Lock()
	defer s.seqMu.Unlock()
	return s.sequences[contestID]
}

func (s *ContestStandingsService) computeFromSnapshot(snap *repository.ContestScoringSnapshot) ([]model.ContestStandingRow, []repository.ParticipantScoreUpdate) {
	problems := make([]ScoringProblem, len(snap.Problems))
	for i, p := range snap.Problems {
		problems[i] = ScoringProblem{
			ProblemID:    p.ProblemID,
			Label:        p.Label,
			DisplayOrder: p.DisplayOrder,
			MaxScore:     p.MaxScore,
		}
	}

	participants := make([]ScoringParticipant, len(snap.Participants))
	for i, pt := range snap.Participants {
		participants[i] = ScoringParticipant{
			UserID:      pt.UserID,
			Username:    pt.Username,
			CountryCode: pt.CountryCode,
			Rating:      pt.Rating,
		}
	}

	subs := make([]ScoringSubmission, len(snap.Submissions))
	for i, sb := range snap.Submissions {
		subs[i] = ScoringSubmission{
			SubmissionID:    sb.SubmissionID,
			UserID:          sb.UserID,
			ProblemID:       sb.ProblemID,
			Verdict:         sb.Verdict,
			PassedTestCases: sb.PassedTestCases,
			TotalTestCases:  sb.TotalTestCases,
			SubmittedAt:     sb.SubmittedAt,
		}
	}

	contest := ScoringContest{
		ContestID:       snap.Contest.ContestID,
		ContestCode:     snap.Contest.ContestCode,
		ContestName:     snap.Contest.ContestName,
		ScoringType:     snap.Contest.ScoringType,
		StartTime:       snap.Contest.StartTime,
		DurationMinutes: snap.Contest.DurationMinutes,
	}

	standings, scores := ComputeContestStandings(contest, problems, participants, subs, s.rules)
	updates := make([]repository.ParticipantScoreUpdate, len(scores))
	for i, sc := range scores {
		updates[i] = repository.ParticipantScoreUpdate{
			UserID:         sc.UserID,
			ProblemsSolved: sc.ProblemsSolved,
			TotalScore:     sc.TotalScore,
			Penalty:        sc.Penalty,
			FinalRank:      sc.FinalRank,
		}
	}
	return standings, updates
}

// GetStandings computes and returns the current rule-consistent contest standings without mutating state.
func (s *ContestStandingsService) GetStandings(ctx context.Context, idOrCode string) (*model.ContestStandingsResponse, error) {
	if s == nil || s.contests == nil {
		return nil, repository.ErrNilDB
	}

	snap, err := s.contests.LoadContestSnapshot(ctx, idOrCode)
	if err != nil {
		return nil, err
	}
	if time.Now().UTC().Before(snap.Contest.StartTime.UTC()) {
		return nil, repository.ErrContestNotStarted
	}

	standings, _ := s.computeFromSnapshot(snap)
	return &model.ContestStandingsResponse{
		ContestID:   snap.Contest.ContestID,
		ContestCode: snap.Contest.ContestCode,
		ContestName: snap.Contest.ContestName,
		ScoringType: NormalizeScoringType(snap.Contest.ScoringType),
		Sequence:    s.currentSequence(snap.Contest.ContestID),
		UpdatedAt:   time.Now().UTC().Format(time.RFC3339),
		Standings:   standings,
	}, nil
}

// ResolveRoom validates a contest room identifier and returns its canonical room key + initial standings.
func (s *ContestStandingsService) ResolveRoom(ctx context.Context, idOrCode string) (string, *model.ContestStandingsResponse, error) {
	standings, err := s.GetStandings(ctx, idOrCode)
	if err != nil {
		return "", nil, err
	}
	return RoomKey(standings.ContestID), standings, nil
}

// RecalculateAndBroadcast locks the contest scoring lane, recalculates and persists all participant
// scores and ranks from committed submissions, and broadcasts the ordered update to the contest WS room.
func (s *ContestStandingsService) RecalculateAndBroadcast(
	ctx context.Context,
	idOrCode string,
	triggeredBySubmissionID *int64,
) (*model.ContestStandingsResponse, error) {
	if s == nil || s.contests == nil {
		return nil, repository.ErrNilDB
	}

	meta, err := s.contests.ResolveContestMeta(ctx, idOrCode)
	if err != nil {
		return nil, err
	}

	mu := s.contestLock(meta.ContestID)
	mu.Lock()
	defer mu.Unlock()

	persistedMeta, standings, err := s.contests.RecalculateStandingsTx(ctx, meta.ContestID, s.computeFromSnapshot)
	if err != nil {
		return nil, err
	}

	seq := s.nextSequence(persistedMeta.ContestID)
	nowISO := time.Now().UTC().Format(time.RFC3339)
	scoringType := NormalizeScoringType(persistedMeta.ScoringType)

	resp := &model.ContestStandingsResponse{
		ContestID:   persistedMeta.ContestID,
		ContestCode: persistedMeta.ContestCode,
		ContestName: persistedMeta.ContestName,
		ScoringType: scoringType,
		Sequence:    seq,
		UpdatedAt:   nowISO,
		Standings:   standings,
	}

	if s.hub != nil {
		s.hub.Broadcast(RoomKey(persistedMeta.ContestID), model.StandingsBroadcastMessage{
			Type:                    "standings_update",
			ContestID:               persistedMeta.ContestID,
			ContestCode:             persistedMeta.ContestCode,
			ScoringType:             scoringType,
			Sequence:                seq,
			TriggeredBySubmissionID: triggeredBySubmissionID,
			UpdatedAt:               nowISO,
			Standings:               standings,
		})
	}

	return resp, nil
}

// SubmitAndMaybeBroadcast persists a new submission and triggers a contest standings update when contest-scoped.
func (s *ContestStandingsService) SubmitAndMaybeBroadcast(ctx context.Context, req model.CreateSubmissionRequest) (*model.Submission, error) {
	if s == nil || s.submissions == nil {
		return nil, repository.ErrNilDB
	}
	sub, err := s.submissions.CreateSubmission(ctx, req)
	if err != nil {
		return nil, err
	}
	if sub.ContestID != nil && s.contests != nil {
		_, _ = s.RecalculateAndBroadcast(ctx, strconv.FormatInt(*sub.ContestID, 10), &sub.SubmissionID)
	}
	return sub, nil
}

// JudgeSubmission persists a judged submission result and recalculates + broadcasts live contest standings.
func (s *ContestStandingsService) JudgeSubmission(
	ctx context.Context,
	submissionID int64,
	req model.JudgeSubmissionRequest,
) (*model.JudgeSubmissionResponse, error) {
	if s == nil || s.submissions == nil {
		return nil, repository.ErrNilDB
	}
	if !IsValidVerdict(req.Verdict) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidVerdict, req.Verdict)
	}

	sub, err := s.submissions.RecordJudgedSubmission(ctx, submissionID, req)
	if err != nil {
		return nil, err
	}

	resp := &model.JudgeSubmissionResponse{
		Submission: sub,
	}
	if sub.ContestID != nil && s.contests != nil {
		standings, err := s.RecalculateAndBroadcast(ctx, strconv.FormatInt(*sub.ContestID, 10), &sub.SubmissionID)
		if err != nil {
			return nil, err
		}
		resp.Standings = standings
	}

	return resp, nil
}

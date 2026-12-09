package service

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

const (
	ScoringTypeICPC       = "ICPC"
	ScoringTypeIOI        = "IOI"
	ScoringTypeCodeforces = "CODEFORCES"
)

// ScoringRules configures penalty and score calculation constants for a contest.
type ScoringRules struct {
	WrongPenaltyMinutes     int
	WrongPenaltyPoints      int
	MinCodeforcesScoreRatio float64
	PenalizeCE              bool
}

// DefaultScoringRules returns the standard scoring parameters for the platform.
func DefaultScoringRules() ScoringRules {
	return ScoringRules{
		WrongPenaltyMinutes:     20,
		WrongPenaltyPoints:      50,
		MinCodeforcesScoreRatio: 0.30,
		PenalizeCE:              false,
	}
}

// ScoringContest holds contest-level metadata required for scoring.
type ScoringContest struct {
	ContestID       int64
	ContestCode     string
	ContestName     string
	ScoringType     string
	StartTime       time.Time
	DurationMinutes int
}

// ScoringProblem holds per-problem metadata for a contest.
type ScoringProblem struct {
	ProblemID    int64
	Label        string
	DisplayOrder int
	MaxScore     *int
}

// ScoringParticipant identifies a registered contest participant.
type ScoringParticipant struct {
	UserID      int64
	Username    string
	CountryCode *string
	Rating      int
}

// ScoringSubmission is a single contest submission input to the scoring engine.
type ScoringSubmission struct {
	SubmissionID    int64
	UserID          int64
	ProblemID       int64
	Verdict         string
	PassedTestCases int
	TotalTestCases  int
	SubmittedAt     time.Time
}

// ComputedParticipantScore stores the recalculated aggregate totals and rank for persistence.
type ComputedParticipantScore struct {
	UserID         int64
	ProblemsSolved int
	TotalScore     int
	Penalty        int
	FinalRank      int
}

// NormalizeScoringType normalizes scoring type strings and defaults unknown values to ICPC.
func NormalizeScoringType(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case ScoringTypeIOI:
		return ScoringTypeIOI
	case ScoringTypeCodeforces:
		return ScoringTypeCodeforces
	default:
		return ScoringTypeICPC
	}
}

// IsValidVerdict reports whether verdict is allowed by the database schema.
func IsValidVerdict(verdict string) bool {
	switch strings.ToUpper(strings.TrimSpace(verdict)) {
	case "PENDING", "QUEUE", "JUDGING", "AC", "WA", "TLE", "MLE", "RE", "CE", "PE", "SK":
		return true
	default:
		return false
	}
}

func isPendingVerdict(verdict string) bool {
	switch verdict {
	case "PENDING", "QUEUE", "JUDGING":
		return true
	default:
		return false
	}
}

func effectiveProblemMaxScore(scoringType string, prob ScoringProblem) int {
	if prob.MaxScore != nil && *prob.MaxScore > 0 {
		return *prob.MaxScore
	}
	switch scoringType {
	case ScoringTypeCodeforces:
		order := prob.DisplayOrder
		if order <= 0 {
			order = 1
		}
		return 500 * order
	default:
		return 100
	}
}

func formatElapsedHHMM(minutes int) string {
	if minutes < 0 {
		minutes = 0
	}
	return fmt.Sprintf("%d:%02d", minutes/60, minutes%60)
}

func elapsedMinutes(contestStart, submittedAt time.Time, durationMinutes int, clampToDuration bool) int {
	if contestStart.IsZero() || !submittedAt.After(contestStart) {
		return 0
	}
	mins := int(submittedAt.Sub(contestStart).Minutes())
	if clampToDuration && durationMinutes > 0 && mins > durationMinutes {
		return durationMinutes
	}
	return mins
}

// ComputeContestStandings calculates per-problem cells, participant totals, and ranked standings
// deterministically from contest submissions using the configured contest scoring rules.
func ComputeContestStandings(
	contest ScoringContest,
	problems []ScoringProblem,
	participants []ScoringParticipant,
	submissions []ScoringSubmission,
	rules ScoringRules,
) ([]model.ContestStandingRow, []ComputedParticipantScore) {
	scoringType := NormalizeScoringType(contest.ScoringType)

	problemByID := make(map[int64]ScoringProblem, len(problems))
	for _, p := range problems {
		problemByID[p.ProblemID] = p
	}

	rowByUser := make(map[int64]*model.ContestStandingRow, len(participants))
	orderedUsers := make([]*model.ContestStandingRow, 0, len(participants))
	for _, pt := range participants {
		row := &model.ContestStandingRow{
			UserID:         pt.UserID,
			Username:       pt.Username,
			CountryCode:    pt.CountryCode,
			Rating:         pt.Rating,
			ProblemResults: make(map[string]model.ContestStandingProblemResult),
		}
		rowByUser[pt.UserID] = row
		orderedUsers = append(orderedUsers, row)
	}

	sortedSubs := make([]ScoringSubmission, len(submissions))
	copy(sortedSubs, submissions)
	sort.Slice(sortedSubs, func(i, j int) bool {
		if !sortedSubs[i].SubmittedAt.Equal(sortedSubs[j].SubmittedAt) {
			return sortedSubs[i].SubmittedAt.Before(sortedSubs[j].SubmittedAt)
		}
		return sortedSubs[i].SubmissionID < sortedSubs[j].SubmissionID
	})

	for _, sub := range sortedSubs {
		row, hasUser := rowByUser[sub.UserID]
		prob, hasProb := problemByID[sub.ProblemID]
		if !hasUser || !hasProb {
			continue
		}

		verdict := strings.ToUpper(strings.TrimSpace(sub.Verdict))
		cell := row.ProblemResults[prob.Label]

		// Pending/in-flight submissions never alter score or wrong attempt penalty,
		// but surface status when the problem has no judged verdict yet.
		if isPendingVerdict(verdict) {
			if !cell.Solved && cell.Attempts == 0 {
				cell.Verdict = verdict
				row.ProblemResults[prob.Label] = cell
			}
			continue
		}

		switch scoringType {
		case ScoringTypeICPC:
			if cell.Solved {
				continue
			}
			cell.Attempts++
			cell.Verdict = verdict
			if verdict == "AC" {
				mins := elapsedMinutes(contest.StartTime, sub.SubmittedAt, contest.DurationMinutes, false)
				cell.Solved = true
				cell.Time = formatElapsedHHMM(mins)
				cell.Penalty = mins + (cell.WrongAttempts * rules.WrongPenaltyMinutes)
				cell.Score = effectiveProblemMaxScore(scoringType, prob)
			} else if verdict != "CE" && verdict != "SK" || rules.PenalizeCE {
				cell.WrongAttempts++
			}

		case ScoringTypeCodeforces:
			mins := elapsedMinutes(contest.StartTime, sub.SubmittedAt, contest.DurationMinutes, true)
			maxPts := effectiveProblemMaxScore(scoringType, prob)
			cell.Attempts++
			if verdict == "AC" {
				cell.Solved = true
				cell.Verdict = "AC"
				cell.Time = formatElapsedHHMM(mins)
				decay := 0
				if contest.DurationMinutes > 0 {
					decay = (maxPts * mins) / (2 * contest.DurationMinutes)
				}
				raw := maxPts - decay - (cell.WrongAttempts * rules.WrongPenaltyPoints)
				floorPts := int(float64(maxPts) * rules.MinCodeforcesScoreRatio)
				if raw < floorPts {
					raw = floorPts
				}
				cell.Score = raw
				cell.Penalty = mins
			} else {
				if !cell.Solved {
					cell.Verdict = verdict
				}
				if verdict != "CE" && verdict != "SK" || rules.PenalizeCE {
					cell.WrongAttempts++
				}
			}

		case ScoringTypeIOI:
			mins := elapsedMinutes(contest.StartTime, sub.SubmittedAt, contest.DurationMinutes, true)
			maxPts := effectiveProblemMaxScore(scoringType, prob)
			subScore := 0
			if verdict == "AC" {
				subScore = maxPts
			} else if sub.TotalTestCases > 0 && sub.PassedTestCases > 0 {
				passed := sub.PassedTestCases
				if passed > sub.TotalTestCases {
					passed = sub.TotalTestCases
				}
				subScore = (maxPts * passed) / sub.TotalTestCases
			}

			cell.Attempts++
			if subScore > cell.Score || (verdict == "AC" && !cell.Solved) {
				cell.Score = subScore
				cell.Time = formatElapsedHHMM(mins)
				cell.Penalty = mins
				cell.Verdict = verdict
			} else if cell.Attempts == 1 && !cell.Solved {
				cell.Verdict = verdict
			}

			if verdict == "AC" {
				cell.Solved = true
				cell.Verdict = "AC"
			} else if !cell.Solved && (verdict != "CE" && verdict != "SK" || rules.PenalizeCE) {
				cell.WrongAttempts++
			}
		}

		row.ProblemResults[prob.Label] = cell
	}

	// Aggregate participant totals across contest problems.
	for _, row := range orderedUsers {
		solved := 0
		totalScore := 0
		totalPenalty := 0

		for _, cell := range row.ProblemResults {
			if cell.Solved {
				solved++
			}
			totalScore += cell.Score
			switch scoringType {
			case ScoringTypeICPC:
				if cell.Solved {
					totalPenalty += cell.Penalty
				}
			default:
				if cell.Score > 0 {
					totalPenalty += cell.Penalty
				}
			}
		}

		row.Solved = solved
		row.TotalScore = totalScore
		row.Penalty = totalPenalty
	}

	// Sort standings according to the configured contest rules.
	sort.Slice(orderedUsers, func(i, j int) bool {
		a, b := orderedUsers[i], orderedUsers[j]
		switch scoringType {
		case ScoringTypeICPC:
			if a.Solved != b.Solved {
				return a.Solved > b.Solved
			}
			if a.Penalty != b.Penalty {
				return a.Penalty < b.Penalty
			}
			if a.TotalScore != b.TotalScore {
				return a.TotalScore > b.TotalScore
			}
		default:
			if a.TotalScore != b.TotalScore {
				return a.TotalScore > b.TotalScore
			}
			if a.Solved != b.Solved {
				return a.Solved > b.Solved
			}
			if a.Penalty != b.Penalty {
				return a.Penalty < b.Penalty
			}
		}
		return strings.ToLower(a.Username) < strings.ToLower(b.Username)
	})

	standings := make([]model.ContestStandingRow, len(orderedUsers))
	scores := make([]ComputedParticipantScore, len(orderedUsers))

	for i, row := range orderedUsers {
		if i == 0 {
			row.Rank = 1
		} else {
			prev := orderedUsers[i-1]
			sameRank := false
			switch scoringType {
			case ScoringTypeICPC:
				sameRank = prev.Solved == row.Solved && prev.Penalty == row.Penalty && prev.TotalScore == row.TotalScore
			default:
				sameRank = prev.TotalScore == row.TotalScore && prev.Solved == row.Solved && prev.Penalty == row.Penalty
			}
			if sameRank {
				row.Rank = prev.Rank
			} else {
				row.Rank = i + 1
			}
		}

		standings[i] = *row
		scores[i] = ComputedParticipantScore{
			UserID:         row.UserID,
			ProblemsSolved: row.Solved,
			TotalScore:     row.TotalScore,
			Penalty:        row.Penalty,
			FinalRank:      row.Rank,
		}
	}

	return standings, scores
}

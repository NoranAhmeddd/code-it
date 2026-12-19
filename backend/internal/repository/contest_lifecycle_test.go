package repository

import (
	"errors"
	"testing"
	"time"
)

func TestValidateContestRegistration(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	futureEnd := now.Add(2 * time.Hour)
	pastEnd := now.Add(-1 * time.Minute)

	cases := []struct {
		name         string
		reviewStatus string
		status       string
		endTime      time.Time
		wantErr      error
	}{
		{name: "approved upcoming before end", reviewStatus: "approved", status: "upcoming", endTime: futureEnd, wantErr: nil},
		{name: "approved active before end", reviewStatus: "approved", status: "active", endTime: futureEnd, wantErr: nil},
		{name: "pending rejected", reviewStatus: "pending", status: "upcoming", endTime: futureEnd, wantErr: ErrContestNotApproved},
		{name: "rejected contest rejected", reviewStatus: "rejected", status: "upcoming", endTime: futureEnd, wantErr: ErrContestNotApproved},
		{name: "cancelled rejected", reviewStatus: "approved", status: "cancelled", endTime: futureEnd, wantErr: ErrContestCancelled},
		{name: "past status rejected", reviewStatus: "approved", status: "past", endTime: futureEnd, wantErr: ErrContestEnded},
		{name: "active status but end_time passed rejected", reviewStatus: "approved", status: "active", endTime: pastEnd, wantErr: ErrContestEnded},
		{name: "at exact end_time rejected", reviewStatus: "approved", status: "active", endTime: now, wantErr: ErrContestEnded},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateContestRegistration(tc.reviewStatus, tc.status, tc.endTime, now)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestValidateContestUnregistration(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	futureStart := now.Add(30 * time.Minute)
	pastStart := now.Add(-1 * time.Minute)

	cases := []struct {
		name      string
		status    string
		startTime time.Time
		wantErr   error
	}{
		{name: "upcoming before start allowed", status: "upcoming", startTime: futureStart, wantErr: nil},
		{name: "upcoming at exact start rejected", status: "upcoming", startTime: now, wantErr: ErrContestAlreadyStarted},
		{name: "upcoming after start_time rejected", status: "upcoming", startTime: pastStart, wantErr: ErrContestAlreadyStarted},
		{name: "active rejected", status: "active", startTime: futureStart, wantErr: ErrContestAlreadyStarted},
		{name: "past rejected", status: "past", startTime: pastStart, wantErr: ErrContestAlreadyStarted},
		{name: "cancelled rejected", status: "cancelled", startTime: futureStart, wantErr: ErrContestAlreadyStarted},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateContestUnregistration(tc.status, tc.startTime, now)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err %v, want %v", err, tc.wantErr)
			}
		})
	}
}

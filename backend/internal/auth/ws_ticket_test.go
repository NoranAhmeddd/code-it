package auth

import (
	"errors"
	"testing"
	"time"
)

func TestWSTicketIssueAndSingleUseConsume(t *testing.T) {
	mgr := NewWSTicketManager(time.Minute)

	ticket, err := mgr.IssueTicket(42)
	if err != nil {
		t.Fatalf("IssueTicket failed: %v", err)
	}

	uid, err := mgr.ConsumeTicket(ticket)
	if err != nil || uid != 42 {
		t.Fatalf("ConsumeTicket = (%d, %v), want (42, nil)", uid, err)
	}

	// Second use must fail (single-use)
	if _, err := mgr.ConsumeTicket(ticket); !errors.Is(err, ErrInvalidWSTicket) {
		t.Fatalf("reused ticket got err %v, want ErrInvalidWSTicket", err)
	}
}

func TestWSTicketExpires(t *testing.T) {
	mgr := NewWSTicketManager(10 * time.Millisecond)

	ticket, err := mgr.IssueTicket(7)
	if err != nil {
		t.Fatalf("IssueTicket failed: %v", err)
	}

	time.Sleep(25 * time.Millisecond)

	if _, err := mgr.ConsumeTicket(ticket); !errors.Is(err, ErrInvalidWSTicket) {
		t.Fatalf("expired ticket got err %v, want ErrInvalidWSTicket", err)
	}
}

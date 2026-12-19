package auth

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

const (
	wsTicketBytes      = 32
	defaultWSTicketTTL = 60 * time.Second
)

var (
	ErrInvalidWSTicket = errors.New("invalid or expired websocket ticket")
)

type wsTicketEntry struct {
	userID    int64
	expiresAt time.Time
}

// WSTicketManager issues single-use, short-lived tickets for browser WebSocket authentication.
type WSTicketManager struct {
	mu      sync.Mutex
	ttl     time.Duration
	tickets map[string]wsTicketEntry
}

func NewWSTicketManager(ttl time.Duration) *WSTicketManager {
	if ttl <= 0 {
		ttl = defaultWSTicketTTL
	}
	return &WSTicketManager{
		ttl:     ttl,
		tickets: make(map[string]wsTicketEntry),
	}
}

// TTLSeconds returns the configured ticket lifetime in whole seconds.
func (m *WSTicketManager) TTLSeconds() int {
	if m == nil || m.ttl <= 0 {
		return int(defaultWSTicketTTL.Seconds())
	}
	return int(m.ttl.Seconds())
}

// IssueTicket creates a single-use random ticket bound to userID.
func (m *WSTicketManager) IssueTicket(userID int64) (string, error) {
	if m == nil {
		return "", fmt.Errorf("websocket ticket manager is not configured")
	}
	if userID <= 0 {
		return "", fmt.Errorf("invalid user id")
	}

	buf := make([]byte, wsTicketBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generating websocket ticket: %w", err)
	}
	ticket := base64.RawURLEncoding.EncodeToString(buf)

	now := time.Now().UTC()
	m.mu.Lock()
	defer m.mu.Unlock()

	for k, entry := range m.tickets {
		if !now.Before(entry.expiresAt) {
			delete(m.tickets, k)
		}
	}

	m.tickets[ticket] = wsTicketEntry{
		userID:    userID,
		expiresAt: now.Add(m.ttl),
	}
	return ticket, nil
}

// ConsumeTicket validates and consumes a single-use ticket, returning the bound userID.
func (m *WSTicketManager) ConsumeTicket(ticket string) (int64, error) {
	if m == nil {
		return 0, ErrInvalidWSTicket
	}
	clean := strings.TrimSpace(ticket)
	if clean == "" {
		return 0, ErrInvalidWSTicket
	}

	now := time.Now().UTC()
	m.mu.Lock()
	entry, ok := m.tickets[clean]
	if ok {
		delete(m.tickets, clean)
	}
	m.mu.Unlock()

	if !ok || !now.Before(entry.expiresAt) {
		return 0, ErrInvalidWSTicket
	}
	return entry.userID, nil
}

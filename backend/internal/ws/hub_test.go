package ws_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/auth"
	"github.com/NoranAhmeddd/code-it/backend/internal/handler"
	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/ws"
)

type stubStandingsCoord struct {
	roomKey string
	resp    *model.ContestStandingsResponse
}

func (s *stubStandingsCoord) GetStandings(_ context.Context, _ string) (*model.ContestStandingsResponse, error) {
	return s.resp, nil
}

func (s *stubStandingsCoord) ResolveRoom(_ context.Context, _ string) (string, *model.ContestStandingsResponse, error) {
	return s.roomKey, s.resp, nil
}

func (s *stubStandingsCoord) RecalculateAndBroadcast(_ context.Context, _ string, _ *int64) (*model.ContestStandingsResponse, error) {
	return s.resp, nil
}

type stubWSContestStore struct {
	accessByContest map[string]*repository.ContestAccessInfo
	participants    map[int64]bool
}

func (s *stubWSContestStore) GetContests(_ context.Context, _ string, _ bool) ([]model.Contest, error) {
	return nil, nil
}

func (s *stubWSContestStore) GetContestDetail(_ context.Context, _, _ string) (*model.ContestDetailResponse, error) {
	return nil, nil
}

func (s *stubWSContestStore) GetParticipants(_ context.Context, _ string) ([]model.ContestParticipant, error) {
	return nil, nil
}

func (s *stubWSContestStore) GetContestAccessInfo(_ context.Context, idOrCode string, userID int64) (*repository.ContestAccessInfo, error) {
	base, ok := s.accessByContest[idOrCode]
	if !ok {
		return nil, repository.ErrNotFound
	}
	copyInfo := *base
	copyInfo.IsParticipant = s.participants[userID]
	return &copyInfo, nil
}

func (s *stubWSContestStore) RegisterParticipant(_ context.Context, _, _ string) error {
	return nil
}

func (s *stubWSContestStore) UnregisterParticipant(_ context.Context, _, _ string) error {
	return nil
}

type stubWSUserLookup struct {
	users map[int64]*model.AuthUser
}

func (s *stubWSUserLookup) GetAuthUserByID(_ context.Context, userID int64) (*model.AuthUser, error) {
	u, ok := s.users[userID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return u, nil
}

func issueTestWSTicket(t *testing.T, serverURL, jwtToken string) string {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, serverURL+"/api/ws/ticket", nil)
	if err != nil {
		t.Fatalf("new ticket request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+jwtToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("ticket request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ticket status=%d want 200", resp.StatusCode)
	}
	var out struct {
		Ticket string `json:"ticket"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode ticket: %v", err)
	}
	return out.Ticket
}

func dialTestWebSocket(t *testing.T, serverURL, path string) (net.Conn, *bufio.Reader) {
	t.Helper()
	addr := strings.TrimPrefix(serverURL, "http://")
	conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}

	req := "GET " + path + " HTTP/1.1\r\n" +
		"Host: " + addr + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n" +
		"Sec-WebSocket-Version: 13\r\n\r\n"
	if _, err := conn.Write([]byte(req)); err != nil {
		t.Fatalf("write handshake failed: %v", err)
	}

	br := bufio.NewReader(conn)
	statusLine, err := br.ReadString('\n')
	if err != nil || !strings.Contains(statusLine, "101") {
		t.Fatalf("expected 101 Switching Protocols, got %q (err=%v)", statusLine, err)
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("reading handshake headers failed: %v", err)
		}
		if line == "\r\n" {
			break
		}
	}
	return conn, br
}

func readServerTextFrame(t *testing.T, conn net.Conn, br *bufio.Reader) []byte {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var hdr [2]byte
	if _, err := io.ReadFull(br, hdr[:]); err != nil {
		t.Fatalf("read frame header failed: %v", err)
	}
	length := int(hdr[1] & 0x7f)
	if length == 126 {
		var ext [2]byte
		if _, err := io.ReadFull(br, ext[:]); err != nil {
			t.Fatalf("read 16-bit len failed: %v", err)
		}
		length = int(ext[0])<<8 | int(ext[1])
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(br, payload); err != nil {
		t.Fatalf("read payload failed: %v", err)
	}
	return payload
}

func TestContestRoomWebSocketAuthorizationAndBroadcast(t *testing.T) {
	hub := ws.NewStandingsHub()
	coord := &stubStandingsCoord{
		roomKey: "contest:1",
		resp: &model.ContestStandingsResponse{
			ContestID:   1,
			ContestCode: "DEMO-CF-001",
			ScoringType: "ICPC",
			Sequence:    1,
			UpdatedAt:   "2026-12-09T23:00:00Z",
			Standings: []model.ContestStandingRow{
				{Rank: 1, UserID: 4, Username: "ahmed_cp", Solved: 1, Penalty: 15, TotalScore: 500},
			},
		},
	}

	cStore := &stubWSContestStore{
		accessByContest: map[string]*repository.ContestAccessInfo{
			"DEMO-CF-001": {ContestID: 1, ReviewStatus: "approved", Status: "active"},
			"1":           {ContestID: 1, ReviewStatus: "approved", Status: "active"},
			"PENDING-1":   {ContestID: 2, ReviewStatus: "pending", Status: "upcoming"},
			"CANCELLED-1": {ContestID: 3, ReviewStatus: "approved", Status: "cancelled"},
		},
		participants: map[int64]bool{
			4: true, // ahmed_cp is registered
		},
	}
	userLookup := &stubWSUserLookup{
		users: map[int64]*model.AuthUser{
			4: {UserID: 4, Username: "ahmed_cp", Role: model.RoleUser, IsActive: true},
			5: {UserID: 5, Username: "outsider", Role: model.RoleUser, IsActive: true},
			1: {UserID: 1, Username: "admin_demo", Role: model.RoleAdmin, IsActive: true},
		},
	}

	tokens := auth.NewTokenManager("test-ws-secret", time.Hour)
	tickets := auth.NewWSTicketManager(time.Minute)
	h := handler.NewContestHandlerWithDeps(cStore, coord, hub, "*").WithWSAuth(tokens, tickets, userLookup)

	requireAuth := middleware.Authenticate(tokens, userLookup)
	wsMux := http.NewServeMux()
	wsMux.Handle("POST /api/ws/ticket", requireAuth(http.HandlerFunc(h.IssueWSTicket)))
	wsMux.HandleFunc("GET /api/ws/contests/{id}", h.ServeStandingsWS)
	wsMux.HandleFunc("GET /ws/contests/{id}", h.ServeStandingsWS)

	mux := middleware.Chain(
		wsMux,
		middleware.Recover,
		middleware.RequestLogger,
		middleware.CORS("*"),
	)

	srv := httptest.NewServer(mux)
	defer srv.Close()

	participantJWT, _ := tokens.GenerateToken(4, "ahmed_cp", model.RoleUser)
	outsiderJWT, _ := tokens.GenerateToken(5, "outsider", model.RoleUser)
	adminJWT, _ := tokens.GenerateToken(1, "admin_demo", model.RoleAdmin)

	// 1. Unauthenticated WS request -> 401
	unauthResp, err := http.Get(srv.URL + "/api/ws/contests/DEMO-CF-001")
	if err != nil {
		t.Fatalf("unauth GET failed: %v", err)
	}
	unauthResp.Body.Close()
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated WS status=%d want 401", unauthResp.StatusCode)
	}

	// 2. Authenticated non-participant User -> 403
	outsiderTicket := issueTestWSTicket(t, srv.URL, outsiderJWT)
	outsiderResp, err := http.Get(srv.URL + "/api/ws/contests/DEMO-CF-001?ticket=" + outsiderTicket)
	if err != nil {
		t.Fatalf("outsider GET failed: %v", err)
	}
	outsiderResp.Body.Close()
	if outsiderResp.StatusCode != http.StatusForbidden {
		t.Fatalf("non-participant WS status=%d want 403", outsiderResp.StatusCode)
	}

	// 3. Reusing consumed ticket -> 401
	reusedResp, err := http.Get(srv.URL + "/api/ws/contests/DEMO-CF-001?ticket=" + outsiderTicket)
	if err != nil {
		t.Fatalf("reused GET failed: %v", err)
	}
	reusedResp.Body.Close()
	if reusedResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("reused ticket WS status=%d want 401", reusedResp.StatusCode)
	}

	// 4. Unapproved / cancelled / missing contests rejected before upgrade
	for _, tc := range []struct {
		code       string
		wantStatus int
	}{
		{"PENDING-1", http.StatusForbidden},
		{"CANCELLED-1", http.StatusForbidden},
		{"NONEXISTENT", http.StatusNotFound},
	} {
		admTicket := issueTestWSTicket(t, srv.URL, adminJWT)
		resp, err := http.Get(srv.URL + "/api/ws/contests/" + tc.code + "?ticket=" + admTicket)
		if err != nil {
			t.Fatalf("%s GET failed: %v", tc.code, err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.wantStatus {
			t.Fatalf("%s WS status=%d want %d", tc.code, resp.StatusCode, tc.wantStatus)
		}
	}

	// 5. Registered participant and Admin connect to same room via short-lived tickets
	partTicket := issueTestWSTicket(t, srv.URL, participantJWT)
	admTicket := issueTestWSTicket(t, srv.URL, adminJWT)

	conn1, br1 := dialTestWebSocket(t, srv.URL, "/api/ws/contests/DEMO-CF-001?ticket="+partTicket)
	defer conn1.Close()

	conn2, br2 := dialTestWebSocket(t, srv.URL, "/ws/contests/1?ticket="+admTicket)
	defer conn2.Close()

	snapBytes := readServerTextFrame(t, conn1, br1)
	var snap model.StandingsBroadcastMessage
	if err := json.Unmarshal(snapBytes, &snap); err != nil {
		t.Fatalf("invalid snapshot JSON: %v", err)
	}
	if snap.Type != "standings_snapshot" || len(snap.Standings) != 1 {
		t.Fatalf("unexpected initial snapshot: %+v", snap)
	}
	_ = readServerTextFrame(t, conn2, br2)

	if got := hub.RoomCount("contest:1"); got != 2 {
		t.Fatalf("expected 2 clients in contest:1, got %d", got)
	}

	subID := int64(42)
	hub.Broadcast("contest:1", model.StandingsBroadcastMessage{
		Type:                    "standings_update",
		ContestID:               1,
		ContestCode:             "DEMO-CF-001",
		ScoringType:             "ICPC",
		Sequence:                2,
		TriggeredBySubmissionID: &subID,
		UpdatedAt:               "2026-12-09T23:05:00Z",
		Standings: []model.ContestStandingRow{
			{Rank: 1, UserID: 4, Username: "ahmed_cp", Solved: 2, Penalty: 45, TotalScore: 1500},
		},
	})

	for idx, client := range []struct {
		c net.Conn
		r *bufio.Reader
	}{{conn1, br1}, {conn2, br2}} {
		msgBytes := readServerTextFrame(t, client.c, client.r)
		var msg model.StandingsBroadcastMessage
		if err := json.Unmarshal(msgBytes, &msg); err != nil {
			t.Fatalf("client %d invalid update JSON: %v", idx, err)
		}
		if msg.Type != "standings_update" || msg.Sequence != 2 || msg.Standings[0].Solved != 2 {
			t.Fatalf("client %d unexpected broadcast: %+v", idx, msg)
		}
	}
}

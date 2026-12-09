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

	"github.com/NoranAhmeddd/code-it/backend/internal/handler"
	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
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

func TestContestRoomWebSocketSnapshotAndBroadcastThroughMiddleware(t *testing.T) {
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

	h := handler.NewContestHandlerWithDeps(nil, coord, hub, "*")
	wsMux := http.NewServeMux()
	wsMux.HandleFunc("GET /api/ws/contests/{id}", h.ServeStandingsWS)
	mux := middleware.Chain(
		wsMux,
		middleware.Recover,
		middleware.RequestLogger,
		middleware.CORS("*"),
	)

	srv := httptest.NewServer(mux)
	defer srv.Close()

	conn1, br1 := dialTestWebSocket(t, srv.URL, "/api/ws/contests/DEMO-CF-001")
	defer conn1.Close()

	conn2, br2 := dialTestWebSocket(t, srv.URL, "/api/ws/contests/1")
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

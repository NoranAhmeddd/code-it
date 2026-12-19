package ws

import (
	"encoding/json"
	"log"
	"sync"
	"time"
)

const clientSendBufferSize = 64

// Client represents a subscribed WebSocket participant inside one contest room.
type Client struct {
	roomID string
	userID int64
	conn   *Conn
	send   chan []byte
	hub    *StandingsHub
	mu     sync.RWMutex
	closed bool
}

// NewClient wraps an upgraded WebSocket Conn and registers it in the hub room.
func NewClient(hub *StandingsHub, roomID string, conn *Conn) *Client {
	return NewClientWithUser(hub, roomID, conn, 0)
}

// NewClientWithUser wraps an upgraded WebSocket Conn associated with a specific user ID.
func NewClientWithUser(hub *StandingsHub, roomID string, conn *Conn, userID int64) *Client {
	return &Client{
		roomID: roomID,
		userID: userID,
		conn:   conn,
		send:   make(chan []byte, clientSendBufferSize),
		hub:    hub,
	}
}

// UserID returns the authenticated user ID associated with this WebSocket client.
func (c *Client) UserID() int64 {
	if c == nil {
		return 0
	}
	return c.userID
}

func (c *Client) closeSend() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.closed {
		c.closed = true
		close(c.send)
	}
}

// TrySend safely queues payload if the client is still open and has buffer space.
// Returns true if queued, false if closed or full.
func (c *Client) TrySend(data []byte) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.closed {
		return false
	}
	select {
	case c.send <- data:
		return true
	default:
		return false
	}
}

// Serve runs the client's read and write pumps until the WebSocket disconnects.
// If initialPayload is non-empty, it is queued immediately upon join.
func (c *Client) Serve(initialPayload []byte) {
	c.hub.Join(c.roomID, c)
	if len(initialPayload) > 0 {
		_ = c.TrySend(initialPayload)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		c.writePump()
	}()

	c.conn.readLoop()
	c.hub.Leave(c)
	_ = c.conn.Close()
	<-done
}

func (c *Client) writePump() {
	ticker := time.NewTicker(defaultPingPeriod)
	defer ticker.Stop()

	for {
		select {
		case msg, ok := <-c.send:
			if !ok {
				return
			}
			if err := c.conn.WriteText(msg); err != nil {
				return
			}
		case <-ticker.C:
			if err := c.conn.WritePing(nil); err != nil {
				return
			}
		}
	}
}

// StandingsHub manages contest-scoped WebSocket rooms and fan-out broadcasts.
type StandingsHub struct {
	mu    sync.RWMutex
	rooms map[string]map[*Client]struct{}
}

// NewStandingsHub creates a contest WebSocket room hub.
func NewStandingsHub() *StandingsHub {
	return &StandingsHub{
		rooms: make(map[string]map[*Client]struct{}),
	}
}

// Join adds a client to roomID.
func (h *StandingsHub) Join(roomID string, client *Client) {
	if h == nil || client == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.rooms[roomID] == nil {
		h.rooms[roomID] = make(map[*Client]struct{})
	}
	h.rooms[roomID][client] = struct{}{}
}

// Leave removes a client from its room and closes its outbound channel.
func (h *StandingsHub) Leave(client *Client) {
	if h == nil || client == nil {
		return
	}
	h.mu.Lock()
	if members, ok := h.rooms[client.roomID]; ok {
		delete(members, client)
		if len(members) == 0 {
			delete(h.rooms, client.roomID)
		}
	}
	h.mu.Unlock()
	client.closeSend()
}

// RoomCount returns the number of active subscribers in a contest room.
func (h *StandingsHub) RoomCount(roomID string) int {
	if h == nil {
		return 0
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.rooms[roomID])
}

// Broadcast serializes payload to JSON and delivers it non-blockingly to every subscriber in roomID.
func (h *StandingsHub) Broadcast(roomID string, payload any) {
	if h == nil {
		return
	}
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("ws broadcast marshal error (%s): %v", roomID, err)
		return
	}
	h.BroadcastRaw(roomID, data)
}

// BroadcastRaw sends a pre-encoded JSON payload to every subscriber in roomID.
func (h *StandingsHub) BroadcastRaw(roomID string, data []byte) {
	if h == nil || len(data) == 0 {
		return
	}

	h.mu.RLock()
	members := h.rooms[roomID]
	if len(members) == 0 {
		h.mu.RUnlock()
		return
	}
	snapshot := make([]*Client, 0, len(members))
	for client := range members {
		snapshot = append(snapshot, client)
	}
	h.mu.RUnlock()

	for _, client := range snapshot {
		if !client.TrySend(data) {
			// Drop slow or closed subscriber so live updates never block.
			h.Leave(client)
			_ = client.conn.Close()
		}
	}
}

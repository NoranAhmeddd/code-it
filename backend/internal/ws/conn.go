package ws

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	wsMagicGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

	opContinuation byte = 0x0
	opText         byte = 0x1
	opBinary       byte = 0x2
	opClose        byte = 0x8
	opPing         byte = 0x9
	opPong         byte = 0xA

	defaultWriteWait      = 10 * time.Second
	defaultPongWait       = 75 * time.Second
	defaultPingPeriod     = 30 * time.Second
	defaultMaxMessageSize = 64 * 1024
)

var (
	ErrNotWebSocket  = errors.New("request is not a valid WebSocket upgrade")
	ErrOriginBlocked = errors.New("WebSocket origin not allowed")
)

// Conn represents a single hijacked RFC 6455 WebSocket connection.
type Conn struct {
	netConn net.Conn
	br      *bufio.Reader
	bw      *bufio.Writer
	writeMu sync.Mutex
	closeMu sync.Once
	closed  chan struct{}
}

func headerContainsToken(headerVal, token string) bool {
	for _, part := range strings.Split(headerVal, ",") {
		if strings.EqualFold(strings.TrimSpace(part), token) {
			return true
		}
	}
	return false
}

// ComputeAcceptKey returns the RFC 6455 Sec-WebSocket-Accept header value.
func ComputeAcceptKey(challengeKey string) string {
	h := sha1.New()
	_, _ = h.Write([]byte(strings.TrimSpace(challengeKey) + wsMagicGUID))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// Upgrade performs an RFC 6455 HTTP -> WebSocket handshake on w and r.
func Upgrade(w http.ResponseWriter, r *http.Request, allowedOrigin string) (*Conn, error) {
	if r.Method != http.MethodGet {
		return nil, ErrNotWebSocket
	}
	if !headerContainsToken(r.Header.Get("Connection"), "upgrade") ||
		!strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket") {
		return nil, ErrNotWebSocket
	}
	wsKey := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if wsKey == "" {
		return nil, ErrNotWebSocket
	}

	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin != "" && allowedOrigin != "" && allowedOrigin != "*" {
		allowed := false
		for _, candidate := range strings.Split(allowedOrigin, ",") {
			if strings.EqualFold(strings.TrimSpace(candidate), origin) {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, ErrOriginBlocked
		}
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		return nil, fmt.Errorf("response writer does not support hijacking")
	}

	netConn, rw, err := hijacker.Hijack()
	if err != nil {
		return nil, fmt.Errorf("hijack failed: %w", err)
	}

	acceptKey := ComputeAcceptKey(wsKey)
	response := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + acceptKey + "\r\n\r\n"

	if err := netConn.SetWriteDeadline(time.Now().Add(defaultWriteWait)); err != nil {
		_ = netConn.Close()
		return nil, err
	}
	if _, err := rw.WriteString(response); err != nil {
		_ = netConn.Close()
		return nil, err
	}
	if err := rw.Flush(); err != nil {
		_ = netConn.Close()
		return nil, err
	}
	_ = netConn.SetWriteDeadline(time.Time{})

	return &Conn{
		netConn: netConn,
		br:      rw.Reader,
		bw:      rw.Writer,
		closed:  make(chan struct{}),
	}, nil
}

// WriteText sends a UTF-8 text WebSocket frame to the client.
func (c *Conn) WriteText(payload []byte) error {
	return c.writeFrame(opText, payload)
}

// WritePing sends a ping control frame to keep the connection alive.
func (c *Conn) WritePing(payload []byte) error {
	if len(payload) > 125 {
		payload = payload[:125]
	}
	return c.writeFrame(opPing, payload)
}

// Close sends a close control frame and closes the underlying TCP connection.
func (c *Conn) Close() error {
	var closeErr error
	c.closeMu.Do(func() {
		close(c.closed)
		_ = c.writeFrame(opClose, []byte{0x03, 0xe8}) // 1000 Normal Closure
		closeErr = c.netConn.Close()
	})
	return closeErr
}

func (c *Conn) writeFrame(opcode byte, payload []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	if err := c.netConn.SetWriteDeadline(time.Now().Add(defaultWriteWait)); err != nil {
		return err
	}

	var header [10]byte
	header[0] = 0x80 | (opcode & 0x0f) // FIN=1

	n := len(payload)
	headerLen := 2
	switch {
	case n <= 125:
		header[1] = byte(n)
	case n <= 65535:
		header[1] = 126
		binary.BigEndian.PutUint16(header[2:4], uint16(n))
		headerLen = 4
	default:
		header[1] = 127
		binary.BigEndian.PutUint64(header[2:10], uint64(n))
		headerLen = 10
	}

	if _, err := c.bw.Write(header[:headerLen]); err != nil {
		return err
	}
	if n > 0 {
		if _, err := c.bw.Write(payload); err != nil {
			return err
		}
	}
	return c.bw.Flush()
}

// readLoop drains client frames, handles ping/close control frames, and exits on disconnect.
func (c *Conn) readLoop() {
	_ = c.netConn.SetReadDeadline(time.Now().Add(defaultPongWait))
	for {
		opcode, payload, err := c.readFrame(defaultMaxMessageSize)
		if err != nil {
			return
		}
		_ = c.netConn.SetReadDeadline(time.Now().Add(defaultPongWait))
		switch opcode {
		case opPing:
			if err := c.writeFrame(opPong, payload); err != nil {
				return
			}
		case opPong:
			// Keepalive acknowledged.
		case opClose:
			return
		default:
			// Server->client room stream ignores unsolicited client text/binary messages.
		}
	}
}

func (c *Conn) readFrame(maxSize int64) (byte, []byte, error) {
	var assembled []byte
	var messageOpcode byte

	for {
		var hdr [2]byte
		if _, err := io.ReadFull(c.br, hdr[:]); err != nil {
			return 0, nil, err
		}

		fin := (hdr[0] & 0x80) != 0
		opcode := hdr[0] & 0x0f
		masked := (hdr[1] & 0x80) != 0
		length := uint64(hdr[1] & 0x7f)

		if length == 126 {
			var ext [2]byte
			if _, err := io.ReadFull(c.br, ext[:]); err != nil {
				return 0, nil, err
			}
			length = uint64(binary.BigEndian.Uint16(ext[:]))
		} else if length == 127 {
			var ext [8]byte
			if _, err := io.ReadFull(c.br, ext[:]); err != nil {
				return 0, nil, err
			}
			length = binary.BigEndian.Uint64(ext[:])
		}

		if length > uint64(maxSize) || uint64(len(assembled))+length > uint64(maxSize) {
			return 0, nil, fmt.Errorf("websocket frame exceeds max size")
		}

		var maskKey [4]byte
		if masked {
			if _, err := io.ReadFull(c.br, maskKey[:]); err != nil {
				return 0, nil, err
			}
		}

		payload := make([]byte, length)
		if length > 0 {
			if _, err := io.ReadFull(c.br, payload); err != nil {
				return 0, nil, err
			}
			if masked {
				for i := range payload {
					payload[i] ^= maskKey[i%4]
				}
			}
		}

		// Control frames may be interleaved inside fragmented messages and are never fragmented.
		if opcode >= 0x8 {
			return opcode, payload, nil
		}

		if opcode != opContinuation {
			messageOpcode = opcode
		}
		assembled = append(assembled, payload...)

		if fin {
			return messageOpcode, assembled, nil
		}
	}
}

package client

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

type WSEventType string

const (
	WSEventPacket  WSEventType = "packet"
	WSEventMessage WSEventType = "message"
)

// WSEvent is CoreScope's WebSocket envelope. The server encodes it as a Go
// struct with exported fields (observed as {"Type":...,"Data":...}), while
// CoreScope's own docs describe it lower-cased ({"type":...,"data":...}); we
// accept either casing so a schema tweak on either side doesn't break us.
type WSEvent struct {
	Type WSEventType
	Data json.RawMessage
}

func (e *WSEvent) UnmarshalJSON(b []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if v, ok := firstOf(raw, "type", "Type"); ok {
		var s string
		if err := json.Unmarshal(v, &s); err == nil {
			e.Type = WSEventType(s)
		}
	}
	if v, ok := firstOf(raw, "data", "Data"); ok {
		e.Data = v
	}
	return nil
}

func firstOf(m map[string]json.RawMessage, keys ...string) (json.RawMessage, bool) {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			return v, true
		}
	}
	return nil, false
}

// WSPacketData is the payload of a "packet" event: an observation of a
// packet, optionally including the aggregated Packet if this is a new hash.
type WSPacketData struct {
	Packet
	Full *Packet `json:"packet,omitempty"`
}

type ConnStatus string

const (
	StatusConnecting   ConnStatus = "connecting"
	StatusConnected    ConnStatus = "connected"
	StatusReconnecting ConnStatus = "reconnecting"
)

// WSClient maintains a resilient connection to CoreScope's WebSocket,
// reconnecting with exponential backoff+jitter on any drop.
type WSClient struct {
	url    string
	events chan WSEvent
	status chan ConnStatus
	// Log receives connection lifecycle events and malformed-frame notices.
	// Defaults to discarding everything.
	Log *log.Logger
}

func NewWSClient(wsURL string) *WSClient {
	return &WSClient{
		url:    wsURL,
		events: make(chan WSEvent, 256),
		status: make(chan ConnStatus, 8),
		Log:    log.New(io.Discard, "", 0),
	}
}

func (c *WSClient) Events() <-chan WSEvent    { return c.events }
func (c *WSClient) Status() <-chan ConnStatus { return c.status }

// Run blocks, maintaining the connection until ctx is cancelled.
func (c *WSClient) Run(ctx context.Context) {
	backoff := time.Second
	const maxBackoff = 30 * time.Second

	for {
		if ctx.Err() != nil {
			return
		}
		c.sendStatus(StatusConnecting)
		c.Log.Printf("connecting to %s", c.url)
		if err := c.connectAndRead(ctx); err != nil {
			c.Log.Printf("connection lost: %v (backoff %s)", err, backoff)
			backoff = min(backoff*2, maxBackoff)
		} else {
			backoff = time.Second
		}
		if ctx.Err() != nil {
			return
		}
		c.sendStatus(StatusReconnecting)

		jitter := time.Duration(rand.Int63n(int64(backoff) / 2))
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff + jitter):
		}
	}
}

func (c *WSClient) connectAndRead(ctx context.Context) error {
	dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	header := http.Header{"User-Agent": {DefaultUserAgent}}
	conn, _, err := dialer.DialContext(ctx, c.url, header)
	if err != nil {
		return err
	}
	defer conn.Close()

	c.Log.Printf("connected to %s", c.url)
	c.sendStatus(StatusConnected)

	const pongWait = 90 * time.Second
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	done := make(chan struct{})
	go func() {
		<-ctx.Done()
		conn.Close()
		close(done)
	}()

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		conn.SetReadDeadline(time.Now().Add(pongWait))
		var ev WSEvent
		if err := json.Unmarshal(msg, &ev); err != nil {
			c.Log.Printf("skipping malformed frame (%d bytes): %v", len(msg), err)
			continue // skip malformed frames rather than killing the connection
		}
		select {
		case c.events <- ev:
		case <-ctx.Done():
			return nil
		}
	}
}

func (c *WSClient) sendStatus(s ConnStatus) {
	select {
	case c.status <- s:
	default:
		// drop if nobody's listening fast enough; latest status wins on next send
	}
}

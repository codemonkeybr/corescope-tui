package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestWSEventUnmarshalBothCasings(t *testing.T) {
	cases := []string{
		`{"type":"packet","data":{"hash":"abc"}}`,
		`{"Type":"packet","Data":{"hash":"abc"}}`,
	}
	for _, c := range cases {
		var ev WSEvent
		if err := json.Unmarshal([]byte(c), &ev); err != nil {
			t.Fatalf("unmarshal %s: %v", c, err)
		}
		if ev.Type != WSEventPacket {
			t.Fatalf("expected packet type, got %q", ev.Type)
		}
		if !strings.Contains(string(ev.Data), "abc") {
			t.Fatalf("expected data to contain hash, got %s", ev.Data)
		}
	}
}

func TestWSClientReceivesEvents(t *testing.T) {
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Log(err)
			return
		}
		defer conn.Close()
		conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"packet","data":{"hash":"deadbeef"}}`))
		time.Sleep(200 * time.Millisecond)
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	c := NewWSClient(wsURL)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	go c.Run(ctx)

	select {
	case ev := <-c.Events():
		if ev.Type != WSEventPacket {
			t.Fatalf("expected packet event, got %q", ev.Type)
		}
	case <-time.After(1500 * time.Millisecond):
		t.Fatal("timed out waiting for event")
	}
}

func TestWSClientReconnectsAfterDrop(t *testing.T) {
	upgrader := websocket.Upgrader{}
	connCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		connCount++
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		conn.Close() // immediately drop, forcing the client to reconnect
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	c := NewWSClient(wsURL)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	go c.Run(ctx)

	seen := map[ConnStatus]bool{}
	timeout := time.After(2500 * time.Millisecond)
loop:
	for {
		select {
		case s := <-c.Status():
			seen[s] = true
			if seen[StatusReconnecting] {
				break loop
			}
		case <-timeout:
			break loop
		}
	}
	if !seen[StatusReconnecting] {
		t.Fatal("expected client to report reconnecting status after connection drop")
	}
}

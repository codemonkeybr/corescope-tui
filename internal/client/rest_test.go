package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestIATACoords(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"coords":{"SFO":{"lat":37.6213,"lon":-122.379},"YVR":{"lat":49.1967,"lon":-123.1815}}}`))
	}))
	defer srv.Close()

	c := NewREST(srv.URL, time.Second)
	coords, err := c.IATACoords(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(coords) != 2 || coords["SFO"].Lat != 37.6213 {
		t.Fatalf("unexpected coords: %+v", coords)
	}
}

func TestNodesBareArray(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"public_key":"abc","name":"n1","role":"repeater","lat":1.5,"lon":2.5}]`))
	}))
	defer srv.Close()

	c := NewREST(srv.URL, time.Second)
	nodes, err := c.Nodes(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nodes) != 1 || nodes[0].PublicKey != "abc" || nodes[0].Role != "repeater" {
		t.Fatalf("unexpected nodes: %+v", nodes)
	}
}

func TestNodesEnvelope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"nodes":[{"public_key":"xyz","role":"companion"}],"total":1}`))
	}))
	defer srv.Close()

	c := NewREST(srv.URL, time.Second)
	nodes, err := c.Nodes(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nodes) != 1 || nodes[0].PublicKey != "xyz" {
		t.Fatalf("unexpected nodes: %+v", nodes)
	}
}

func TestGetHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewREST(srv.URL, time.Second)
	if _, err := c.Nodes(context.Background()); err == nil {
		t.Fatal("expected error on 500 response")
	}
}

// TestRetryOnEmptyBody guards against a real failure observed against a
// live public CoreScope instance: the server returns 200 with an
// empty/truncated body (no transport-level error at all), which must still
// be retried rather than surfaced immediately as "unexpected end of JSON
// input".
func TestRetryOnEmptyBody(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.WriteHeader(http.StatusOK) // 200 with empty body, no error
			return
		}
		w.Write([]byte(`{"totalPackets":5}`))
	}))
	defer srv.Close()

	c := NewREST(srv.URL, time.Second)
	c.Retries = 1
	s, err := c.Stats(context.Background())
	if err != nil {
		t.Fatalf("expected retry to recover from empty body, got error: %v", err)
	}
	if s.TotalPackets != 5 {
		t.Fatalf("unexpected stats: %+v", s)
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected exactly 2 attempts, got %d", calls)
	}
}

// TestRetryGetsFreshTimeoutPerAttempt guards against a real bug caught during
// development: if every retry attempt shared one deadline set for a single
// attempt's budget, the retry would always fire after the parent context had
// already expired and could never succeed. Each attempt must get its own
// fresh per-attempt timeout.
func TestRetryGetsFreshTimeoutPerAttempt(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		if n == 1 {
			time.Sleep(150 * time.Millisecond) // exceeds the 50ms per-attempt timeout below
			return
		}
		w.Write([]byte(`{"totalPackets":1}`))
	}))
	defer srv.Close()

	c := NewREST(srv.URL, 50*time.Millisecond)
	c.Retries = 1
	s, err := c.Stats(context.Background())
	if err != nil {
		t.Fatalf("expected retry to succeed, got error: %v", err)
	}
	if s.TotalPackets != 1 {
		t.Fatalf("unexpected stats: %+v", s)
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected exactly 2 attempts, got %d", calls)
	}
}

func TestStats(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"totalPackets":42,"totalNodes":7,"version":"3.9.2"}`))
	}))
	defer srv.Close()

	c := NewREST(srv.URL, time.Second)
	s, err := c.Stats(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.TotalPackets != 42 || s.TotalNodes != 7 || s.Version != "3.9.2" {
		t.Fatalf("unexpected stats: %+v", s)
	}
}

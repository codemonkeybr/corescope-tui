package client

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

// DefaultUserAgent identifies this tool honestly to whatever is in front of
// a CoreScope instance (CDN, reverse proxy, etc.), rather than spoofing a
// browser. Override via REST.UserAgent if a deployment's edge specifically
// blocks non-browser clients.
const DefaultUserAgent = "corescope-tui/0.1 (+https://github.com/Kpa-clawbot/CoreScope)"

// REST is a thin, typed wrapper around CoreScope's public HTTP API.
type REST struct {
	baseURL   string
	http      *http.Client
	timeout   time.Duration // per-attempt budget; callers should not pre-deadline ctx to this same duration
	UserAgent string
	// Retries is how many additional attempts a failed GET gets before
	// giving up, to ride out a cold/slow public instance. 0 disables retries.
	Retries int
	// Log receives per-attempt diagnostics (attempt number, outcome, body
	// size/preview on failure). Defaults to discarding everything; set via
	// SetLogger to help diagnose a specific deployment's flakiness.
	Log *log.Logger
}

func NewREST(baseURL string, timeout time.Duration) *REST {
	return &REST{
		baseURL:   baseURL,
		http:      &http.Client{Transport: http1OnlyTransport()},
		timeout:   timeout,
		UserAgent: DefaultUserAgent,
		Retries:   1,
		Log:       log.New(io.Discard, "", 0),
	}
}

// http1OnlyTransport builds a Transport that never negotiates HTTP/2. This
// app only makes a handful of periodic REST calls, so HTTP/2 multiplexing
// buys nothing, while it has been observed (against a real CoreScope
// deployment, from some networks) to fail with "stream error: ...
// INTERNAL_ERROR" under concurrent requests — and because Go pools/reuses
// the same HTTP/2 connection, a retry over that same broken connection can
// hit the exact same error again.
//
// Both TLSClientConfig.NextProtos and TLSNextProto must be set explicitly
// here: NextProtos controls what the client actually offers in the TLS ALPN
// handshake (excluding "h2" is what stops the server from selecting it in
// the first place), while TLSNextProto controls whether Go's transport
// wires up HTTP/2 wire-protocol handling at all. Setting only the latter
// (e.g. via http.DefaultTransport.Clone(), which can inherit an
// already-h2-configured TLSClientConfig from shared global state) still
// lets the server pick "h2" over ALPN while leaving the client with no code
// to actually speak it — the client then tries to parse raw HTTP/2 frames
// as an HTTP/1.1 status line and fails with "malformed HTTP response".
func http1OnlyTransport() *http.Transport {
	return &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		TLSClientConfig:       &tls.Config{NextProtos: []string{"http/1.1"}},
		TLSNextProto:          map[string]func(string, *tls.Conn) http.RoundTripper{},
		ForceAttemptHTTP2:     false,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
}

// get retries up to r.Retries times, each attempt getting its own fresh
// r.timeout budget rather than sharing one deadline across every attempt
// (which would starve later attempts of any time at all).
//
// A response is also retried if the server returned 2xx but the body isn't
// valid JSON (empty or truncated) — observed in practice against a real
// public CoreScope instance, and otherwise invisible to this retry loop
// since doGet() only reports transport-level errors, not payload validity.
func (r *REST) get(ctx context.Context, path string, query url.Values) ([]byte, error) {
	u := r.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var lastErr error
	for attempt := 0; attempt <= r.Retries; attempt++ {
		if attempt > 0 {
			r.Log.Printf("GET %s: retrying (attempt %d/%d) after: %v", path, attempt+1, r.Retries+1, lastErr)
			select {
			case <-time.After(500 * time.Millisecond):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		attemptCtx, cancel := context.WithTimeout(ctx, r.timeout)
		body, err := r.doGet(attemptCtx, u, path)
		cancel()
		if err == nil && !json.Valid(body) {
			err = fmt.Errorf("invalid/truncated JSON response (%d bytes): %s", len(body), previewBody(body))
		}
		if err == nil {
			r.Log.Printf("GET %s: ok, %d bytes (attempt %d)", path, len(body), attempt+1)
			return body, nil
		}
		r.Log.Printf("GET %s: attempt %d failed: %v", path, attempt+1, err)
		lastErr = err
		if ctx.Err() != nil {
			return nil, lastErr
		}
	}
	return nil, lastErr
}

func previewBody(b []byte) string {
	const max = 200
	if len(b) > max {
		return fmt.Sprintf("%q...", b[:max])
	}
	return fmt.Sprintf("%q", b)
}

func (r *REST) doGet(ctx context.Context, u, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if r.UserAgent != "" {
		req.Header.Set("User-Agent", r.UserAgent)
	}
	resp, err := r.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, fmt.Errorf("GET %s: read body: %w", path, err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("GET %s: status %d: %s", path, resp.StatusCode, string(body))
	}
	return body, nil
}

// decodeListOrEnvelope handles CoreScope endpoints that may return either a
// bare JSON array or an object wrapping the array under a named field,
// without requiring the caller to guess which shape a given deployment uses.
func decodeListOrEnvelope[T any](body []byte, envelope any, listField func() []T) ([]T, error) {
	var arr []T
	if err := json.Unmarshal(body, &arr); err == nil {
		return arr, nil
	}
	if err := json.Unmarshal(body, envelope); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return listField(), nil
}

func (r *REST) Nodes(ctx context.Context) ([]Node, error) {
	body, err := r.get(ctx, "/api/nodes", url.Values{"limit": {"2000"}})
	if err != nil {
		return nil, err
	}
	var env nodesEnvelope
	return decodeListOrEnvelope(body, &env, func() []Node { return env.Nodes })
}

func (r *REST) NodeDetail(ctx context.Context, pubkey string) (*Node, error) {
	body, err := r.get(ctx, "/api/nodes/"+url.PathEscape(pubkey), nil)
	if err != nil {
		return nil, err
	}
	var n Node
	if err := json.Unmarshal(body, &n); err != nil {
		return nil, fmt.Errorf("decode node detail: %w", err)
	}
	return &n, nil
}

func (r *REST) Observers(ctx context.Context) ([]Observer, error) {
	body, err := r.get(ctx, "/api/observers", nil)
	if err != nil {
		return nil, err
	}
	var env observersEnvelope
	return decodeListOrEnvelope(body, &env, func() []Observer { return env.Observers })
}

func (r *REST) Packets(ctx context.Context, limit int) ([]Packet, error) {
	body, err := r.get(ctx, "/api/packets", url.Values{"limit": {fmt.Sprint(limit)}})
	if err != nil {
		return nil, err
	}
	var env packetsEnvelope
	return decodeListOrEnvelope(body, &env, func() []Packet { return env.Packets })
}

func (r *REST) Stats(ctx context.Context) (*Stats, error) {
	body, err := r.get(ctx, "/api/stats", nil)
	if err != nil {
		return nil, err
	}
	var s Stats
	if err := json.Unmarshal(body, &s); err != nil {
		return nil, fmt.Errorf("decode stats: %w", err)
	}
	return &s, nil
}

func (r *REST) MapConfig(ctx context.Context) (*MapConfig, error) {
	body, err := r.get(ctx, "/api/config/map", nil)
	if err != nil {
		return nil, err
	}
	var m MapConfig
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, fmt.Errorf("decode map config: %w", err)
	}
	return &m, nil
}

// IATACoords fetches CoreScope's fixed airport/region code -> coordinate
// table, used to let the map view jump ("fly to") a named location.
func (r *REST) IATACoords(ctx context.Context) (map[string]LatLon, error) {
	body, err := r.get(ctx, "/api/iata-coords", nil)
	if err != nil {
		return nil, err
	}
	var env iataCoordsEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("decode iata-coords: %w", err)
	}
	return env.Coords, nil
}

// RawJSON fetches an endpoint and returns the decoded generic JSON value,
// used for the analytics endpoints whose exact schema varies and is best
// rendered generically (see internal/store/flatten.go).
func (r *REST) RawJSON(ctx context.Context, path string) (any, error) {
	body, err := r.get(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return v, nil
}

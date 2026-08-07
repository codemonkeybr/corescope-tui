package client

import (
	"encoding/json"
	"fmt"
	"time"
)

// Time decodes CoreScope's timestamp fields. Real responses use RFC3339
// strings (e.g. "2026-08-07T15:48:55Z"), but the type accepts a bare unix
// second count too in case a given deployment/endpoint emits that instead.
type Time struct {
	time.Time
}

func (t *Time) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*t = Time{}
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		if s == "" {
			*t = Time{}
			return nil
		}
		parsed, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return fmt.Errorf("parse time %q: %w", s, err)
		}
		t.Time = parsed
		return nil
	}
	var sec int64
	if err := json.Unmarshal(b, &sec); err == nil {
		t.Time = time.Unix(sec, 0)
		return nil
	}
	return fmt.Errorf("unsupported time value: %s", b)
}

// RouteType is CoreScope's numeric route classification
// (cmd/server/decoder.go: RouteTransportFlood=0, RouteFlood=1, RouteDirect=2, RouteTransportDirect=3).
type RouteType int

var routeTypeNames = map[RouteType]string{
	0: "transport-flood",
	1: "flood",
	2: "direct",
	3: "transport-direct",
}

func (r RouteType) String() string {
	if s, ok := routeTypeNames[r]; ok {
		return s
	}
	return fmt.Sprintf("route-%d", int(r))
}

// PayloadType is CoreScope's numeric MeshCore payload classification
// (cmd/server/decoder.go payload type constants).
type PayloadType int

var payloadTypeNames = map[PayloadType]string{
	0x00: "REQ",
	0x01: "RESPONSE",
	0x02: "TXT_MSG",
	0x03: "ACK",
	0x04: "ADVERT",
	0x05: "GRP_TXT",
	0x06: "GRP_DATA",
	0x07: "ANON_REQ",
	0x08: "PATH",
	0x09: "TRACE",
	0x0A: "MULTIPART",
	0x0B: "CONTROL",
	0x0F: "RAW_CUSTOM",
}

func (p PayloadType) String() string {
	if s, ok := payloadTypeNames[p]; ok {
		return s
	}
	return fmt.Sprintf("type-%d", int(p))
}

// Node mirrors CoreScope's /api/nodes node object.
type Node struct {
	PublicKey            string  `json:"public_key"`
	Name                 string  `json:"name"`
	Role                 string  `json:"role"`
	Lat                  float64 `json:"lat"`
	Lon                  float64 `json:"lon"`
	LastSeen             Time    `json:"last_seen"`
	FirstSeen            Time    `json:"first_seen"`
	AdvertCount          int     `json:"advert_count"`
	HashSize             int     `json:"hash_size"`
	HashSizeInconsistent bool    `json:"hash_size_inconsistent"`
	ObserverID           string  `json:"observer_id"`
}

// HasPosition reports whether the node has a usable lat/lon for the map view.
func (n Node) HasPosition() bool {
	return n.Lat != 0 || n.Lon != 0
}

// Observer mirrors CoreScope's /api/observers observer object.
type Observer struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	IATA          string  `json:"iata"`
	Lat           float64 `json:"lat"`
	Lon           float64 `json:"lon"`
	LastSeen      Time    `json:"last_seen"`
	FirstSeen     Time    `json:"first_seen"`
	PacketCount   int64   `json:"packet_count"`
	Model         string  `json:"model"`
	Firmware      string  `json:"firmware"`
	ClientVersion string  `json:"client_version"`
	Radio         string  `json:"radio"`
	BatteryMV     int     `json:"battery_mv"`
	UptimeSecs    int64   `json:"uptime_secs"`
	NoiseFloor    float64 `json:"noise_floor"`
}

// HasPosition reports whether the observer has a usable lat/lon.
func (o Observer) HasPosition() bool {
	return o.Lat != 0 || o.Lon != 0
}

// Packet mirrors CoreScope's packet/observation object, used both for
// /api/packets REST results and the "full packet" embedded in WS payloads.
type Packet struct {
	ID               int64           `json:"id"`
	RawHex           string          `json:"raw_hex"`
	Hash             string          `json:"hash"`
	FirstSeen        Time            `json:"first_seen"`
	RouteType        RouteType       `json:"route_type"`
	PayloadType      PayloadType     `json:"payload_type"`
	DecodedJSON      json.RawMessage `json:"decoded_json"`
	ObservationCount int             `json:"observation_count"`
	ObserverID       string          `json:"observer_id"`
	ObserverName     string          `json:"observer_name"`
	SNR              float64         `json:"snr"`
	RSSI             float64         `json:"rssi"`
	PathJSON         string          `json:"path_json"`
	// ResolvedPath is CoreScope's own resolution of each hash-prefixed hop
	// in PathJSON to a full node pubkey, one entry per hop, null where the
	// server itself couldn't disambiguate it. This is what makes animating
	// a packet's real multi-hop route (rather than just ADVERT's own
	// self-reported position) possible without us reimplementing
	// CoreScope's hash-disambiguation logic.
	ResolvedPath []*string `json:"resolved_path"`
	Timestamp    Time      `json:"timestamp"`
}

// ResolvedHops returns ResolvedPath with unresolved (null) entries removed.
func (p Packet) ResolvedHops() []string {
	hops := make([]string, 0, len(p.ResolvedPath))
	for _, h := range p.ResolvedPath {
		if h != nil && *h != "" {
			hops = append(hops, *h)
		}
	}
	return hops
}

// decodedJSONBytes unwraps decoded_json, which CoreScope encodes as a JSON
// string containing JSON (rather than a nested object) — some deployments
// may emit a real object directly, so that shape is accepted too.
func (p Packet) decodedJSONBytes() []byte {
	if len(p.DecodedJSON) == 0 {
		return nil
	}
	var inner string
	if err := json.Unmarshal(p.DecodedJSON, &inner); err == nil {
		return []byte(inner)
	}
	return p.DecodedJSON
}

// TypeLabel returns the most human-readable type available: the inner
// "type" field of decoded_json if present, falling back to the numeric
// payload type's name.
func (p Packet) TypeLabel() string {
	if raw := p.decodedJSONBytes(); raw != nil {
		var obj struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(raw, &obj) == nil && obj.Type != "" {
			return obj.Type
		}
	}
	return p.PayloadType.String()
}

// AdvertInfo extracts the node identity an ADVERT packet announces —
// CoreScope's ADVERT payloads carry the advertiser's own pubkey, name, and
// exact lat/lon directly (unlike other payload types, which only carry
// ambiguous hash-prefixed hop references). ok is false for any other
// payload type, or an ADVERT with no location attached.
func (p Packet) AdvertInfo() (pubKey, name string, lat, lon float64, ok bool) {
	if p.PayloadType != 0x04 {
		return "", "", 0, 0, false
	}
	raw := p.decodedJSONBytes()
	if raw == nil {
		return "", "", 0, 0, false
	}
	var a struct {
		PubKey string  `json:"pubKey"`
		Name   string  `json:"name"`
		Lat    float64 `json:"lat"`
		Lon    float64 `json:"lon"`
	}
	if err := json.Unmarshal(raw, &a); err != nil {
		return "", "", 0, 0, false
	}
	if a.Lat == 0 && a.Lon == 0 {
		return "", "", 0, 0, false
	}
	return a.PubKey, a.Name, a.Lat, a.Lon, true
}

// Stats mirrors /api/stats.
type Stats struct {
	TotalPackets   int64  `json:"totalPackets"`
	TotalNodes     int64  `json:"totalNodes"`
	TotalObservers int64  `json:"totalObservers"`
	Version        string `json:"version"`
}

// MapConfig mirrors /api/config/map: {"center":[lat,lon],"zoom":N}.
type MapConfig struct {
	Center [2]float64 `json:"center"`
	Zoom   float64    `json:"zoom"`
}

// LatLon is a plain coordinate pair, used for /api/iata-coords.
type LatLon struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// iataCoordsEnvelope mirrors /api/iata-coords: {"coords": {"SFO": {"lat":.., "lon":..}, ...}}.
type iataCoordsEnvelope struct {
	Coords map[string]LatLon `json:"coords"`
}

// paginated response envelopes CoreScope commonly uses. Fields are decoded
// permissively: if the top-level JSON is a bare array, callers fall back to
// that instead of the wrapper.
type nodesEnvelope struct {
	Nodes []Node `json:"nodes"`
	Total int    `json:"total"`
}

type observersEnvelope struct {
	Observers []Observer `json:"observers"`
}

type packetsEnvelope struct {
	Packets []Packet `json:"packets"`
	Total   int      `json:"total"`
}

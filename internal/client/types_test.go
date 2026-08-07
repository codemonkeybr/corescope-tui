package client

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTimeUnmarshalRFC3339(t *testing.T) {
	var tm Time
	if err := json.Unmarshal([]byte(`"2026-08-07T15:48:55Z"`), &tm); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := time.Date(2026, 8, 7, 15, 48, 55, 0, time.UTC)
	if !tm.Time.Equal(want) {
		t.Fatalf("got %v, want %v", tm.Time, want)
	}
}

func TestTimeUnmarshalUnixFallback(t *testing.T) {
	var tm Time
	if err := json.Unmarshal([]byte(`1786029952`), &tm); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tm.Unix() != 1786029952 {
		t.Fatalf("got unix %d, want 1786029952", tm.Unix())
	}
}

func TestTimeUnmarshalNullAndEmpty(t *testing.T) {
	for _, raw := range []string{`null`, `""`} {
		var tm Time
		if err := json.Unmarshal([]byte(raw), &tm); err != nil {
			t.Fatalf("unmarshal %s: unexpected error: %v", raw, err)
		}
		if !tm.IsZero() {
			t.Fatalf("unmarshal %s: expected zero time, got %v", raw, tm.Time)
		}
	}
}

func TestNodeDecodesRealShape(t *testing.T) {
	// exact shape observed from a real CoreScope public instance
	raw := `{
		"advert_count": 156,
		"battery_mv": null,
		"first_seen": "2026-07-31T18:04:27Z",
		"hash_size": 3,
		"hash_size_inconsistent": false,
		"last_seen": "2026-08-07T15:48:55Z",
		"lat": 45.403227,
		"lon": -75.675166,
		"name": "OOE_01",
		"public_key": "3301845ae4ab888fe4546407f45230b4a3afc7ebaae2e22aeb6232c797365967",
		"role": "repeater"
	}`
	var n Node
	if err := json.Unmarshal([]byte(raw), &n); err != nil {
		t.Fatalf("unexpected error decoding real node shape: %v", err)
	}
	if n.Name != "OOE_01" || n.Role != "repeater" || n.LastSeen.IsZero() {
		t.Fatalf("unexpected node: %+v", n)
	}
}

func TestPacketDecodesRealShapeAndTypeLabel(t *testing.T) {
	// exact shape observed from a real CoreScope public instance: decoded_json
	// is a JSON string containing escaped JSON, route_type/payload_type are numbers
	raw := `{
		"decoded_json": "{\"type\":\"REQ\",\"destHash\":\"ad\"}",
		"first_seen": "2026-08-07T15:49:20Z",
		"hash": "51e0a2b086ee0a70",
		"id": 3854809,
		"observation_count": 1,
		"observer_id": "D2AF4D178F6073A659E8BA31C39D80A4B68E457BCE3571055DA895A3484E0499",
		"observer_name": "AD-MC-02",
		"path_json": "[\"5E\",\"B3\"]",
		"payload_type": 0,
		"raw_hex": "01065E",
		"route_type": 1,
		"rssi": -60,
		"snr": 12.5,
		"timestamp": "2026-08-07T15:49:20Z"
	}`
	var p Packet
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		t.Fatalf("unexpected error decoding real packet shape: %v", err)
	}
	if p.RouteType.String() != "flood" {
		t.Fatalf("expected route_type 1 to be 'flood', got %q", p.RouteType.String())
	}
	if p.TypeLabel() != "REQ" {
		t.Fatalf("expected TypeLabel to unwrap decoded_json's inner type, got %q", p.TypeLabel())
	}
}

func TestResolvedHopsFiltersNulls(t *testing.T) {
	// exact shape observed from a real CoreScope public instance: some hops
	// in resolved_path are null where even the server couldn't disambiguate
	// the hash-prefix hop reference.
	raw := `{
		"resolved_path": [
			"3fdecc6aae5d9aa46b2a06aa839f346a5fca6181aa0287f281f34568125a0614",
			"7e3d17bb4189a753f3027405d465f7bdb3452f9f0b5428812440c3cc42884382",
			null,
			"ea16f9b9d959a5610c9114b1597cac014719955907e191aa2c402c50669612a3"
		]
	}`
	var p Packet
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	hops := p.ResolvedHops()
	if len(hops) != 3 {
		t.Fatalf("expected 3 resolved hops (null filtered out), got %d: %v", len(hops), hops)
	}
	if hops[0] != "3fdecc6aae5d9aa46b2a06aa839f346a5fca6181aa0287f281f34568125a0614" {
		t.Fatalf("unexpected first hop: %q", hops[0])
	}
}

func TestAdvertInfoExtractsNodePosition(t *testing.T) {
	// exact shape observed from a real CoreScope public instance's ADVERT packet
	raw := `{
		"decoded_json": "{\"type\":\"ADVERT\",\"pubKey\":\"1c4b0021cf2655a267a4eb4513e59b91bcee0a09eb6030eea37cf5bb2fdc1509\",\"lat\":42.693008,\"lon\":-80.332278,\"name\":\"Turkeypoint Repeater\"}",
		"payload_type": 4,
		"observer_id": "A8083E03EC483408966BA3AC3D35E62481787345ED48762330BBDCCD05AD3B7A"
	}`
	var p Packet
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	pubKey, name, lat, lon, ok := p.AdvertInfo()
	if !ok {
		t.Fatal("expected AdvertInfo to succeed for an ADVERT payload with location")
	}
	if pubKey != "1c4b0021cf2655a267a4eb4513e59b91bcee0a09eb6030eea37cf5bb2fdc1509" || name != "Turkeypoint Repeater" {
		t.Fatalf("unexpected pubKey/name: %q %q", pubKey, name)
	}
	if lat != 42.693008 || lon != -80.332278 {
		t.Fatalf("unexpected lat/lon: %v %v", lat, lon)
	}
}

func TestAdvertInfoFalseForNonAdvertOrNoLocation(t *testing.T) {
	var reqPacket Packet
	if err := json.Unmarshal([]byte(`{"payload_type": 0, "decoded_json": "{\"type\":\"REQ\"}"}`), &reqPacket); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, _, _, ok := reqPacket.AdvertInfo(); ok {
		t.Fatal("expected AdvertInfo to fail for a non-ADVERT payload type")
	}

	var advertNoLoc Packet
	if err := json.Unmarshal([]byte(`{"payload_type": 4, "decoded_json": "{\"type\":\"ADVERT\",\"pubKey\":\"abc\"}"}`), &advertNoLoc); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, _, _, ok := advertNoLoc.AdvertInfo(); ok {
		t.Fatal("expected AdvertInfo to fail for an ADVERT with no lat/lon")
	}
}

func TestObserverHasPosition(t *testing.T) {
	var o Observer
	if o.HasPosition() {
		t.Fatal("zero-value observer should not have a position")
	}
	o.Lat = 49.26
	if !o.HasPosition() {
		t.Fatal("expected HasPosition true once lat is set")
	}
}

func TestPayloadTypeFallsBackToNumericLabel(t *testing.T) {
	var p Packet
	if err := json.Unmarshal([]byte(`{"payload_type": 99}`), &p); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.TypeLabel() != "type-99" {
		t.Fatalf("expected fallback label for unknown payload type, got %q", p.TypeLabel())
	}
}

package ui

import (
	"testing"

	"github.com/tesso/corescope-tui/internal/client"
	"github.com/tesso/corescope-tui/internal/geo"
)

func TestBresenhamLineIncludesEndpoints(t *testing.T) {
	pts := bresenhamLine(0, 0, 5, 0)
	if pts[0] != [2]int{0, 0} {
		t.Fatalf("expected line to start at origin, got %v", pts[0])
	}
	if pts[len(pts)-1] != [2]int{5, 0} {
		t.Fatalf("expected line to end at (5,0), got %v", pts[len(pts)-1])
	}
	if len(pts) != 6 {
		t.Fatalf("expected 6 points for a horizontal line of length 5, got %d", len(pts))
	}
}

func TestBresenhamLineDiagonal(t *testing.T) {
	pts := bresenhamLine(0, 0, 3, 3)
	want := [][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}}
	if len(pts) != len(want) {
		t.Fatalf("expected %d points, got %d: %v", len(want), len(pts), pts)
	}
	for i := range want {
		if pts[i] != want[i] {
			t.Fatalf("point %d: got %v, want %v", i, pts[i], want[i])
		}
	}
}

func TestBresenhamLineSinglePoint(t *testing.T) {
	pts := bresenhamLine(4, 4, 4, 4)
	if len(pts) != 1 || pts[0] != [2]int{4, 4} {
		t.Fatalf("expected a single point at (4,4), got %v", pts)
	}
}

func TestBuildPathPointsMultiHop(t *testing.T) {
	m := mapModel{
		proj:   geo.Projector{CenterLat: 0, CenterLon: 0, SpanLat: 10, Width: 20, Height: 10},
		width:  20,
		height: 10,
	}
	// three waypoints descending in latitude, i.e. moving down the grid
	waypoints := []client.LatLon{
		{Lat: 3, Lon: 0},
		{Lat: 0, Lon: 0},
		{Lat: -3, Lon: 0},
	}
	pts, onScreen := m.buildPathPoints(waypoints)
	if !onScreen {
		t.Fatal("expected at least one waypoint to be on screen")
	}
	if len(pts) == 0 {
		t.Fatal("expected a non-empty path")
	}
	if pts[0][1] >= pts[len(pts)-1][1] {
		t.Fatalf("expected row to increase (move down) from first to last waypoint, got %v", pts)
	}
}

func TestBuildPathPointsAllOffScreen(t *testing.T) {
	m := mapModel{
		proj:   geo.Projector{CenterLat: 0, CenterLon: 0, SpanLat: 1, Width: 10, Height: 10},
		width:  10,
		height: 10,
	}
	waypoints := []client.LatLon{{Lat: 80, Lon: 80}, {Lat: 81, Lon: 81}}
	_, onScreen := m.buildPathPoints(waypoints)
	if onScreen {
		t.Fatal("expected no waypoint to be on screen for a far-away path")
	}
}

func TestPayloadTypeColorDistinctAndStable(t *testing.T) {
	seen := map[string]client.PayloadType{}
	for _, pt := range payloadTypeOrder {
		c := payloadTypeColor(pt)
		if again := payloadTypeColor(pt); again != c {
			t.Fatalf("payloadTypeColor(%v) not stable across calls: %v vs %v", pt, c, again)
		}
		if other, dup := seen[string(c)]; dup {
			t.Fatalf("payload types %v and %v got the same color %v", other, pt, c)
		}
		seen[string(c)] = pt
	}
}

func TestPayloadTypeColorFallsBackForUnknownType(t *testing.T) {
	if payloadTypeColor(client.PayloadType(99)) != colorMuted {
		t.Fatal("expected unknown payload type to fall back to colorMuted")
	}
}

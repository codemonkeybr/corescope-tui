package geo

import "testing"

func TestCoastlinesSanity(t *testing.T) {
	if len(Coastlines) < 100 {
		t.Fatalf("expected at least 100 coastline polylines, got %d", len(Coastlines))
	}
	total := 0
	for i, line := range Coastlines {
		if len(line) < 2 {
			t.Fatalf("polyline %d has fewer than 2 points: %v", i, line)
		}
		for _, p := range line {
			if p.Lat < -90 || p.Lat > 90 {
				t.Fatalf("polyline %d: latitude out of range: %v", i, p)
			}
			if p.Lon < -180 || p.Lon > 180 {
				t.Fatalf("polyline %d: longitude out of range: %v", i, p)
			}
			total++
		}
	}
	if total < 1000 {
		t.Fatalf("expected at least 1000 total coastline points, got %d", total)
	}
}

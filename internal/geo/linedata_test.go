package geo

import "testing"

func TestCoastlinesSanity(t *testing.T) {
	checkLineDataset(t, "Coastlines", Coastlines, 100, 1000)
}

func TestBordersSanity(t *testing.T) {
	checkLineDataset(t, "Borders", Borders, 100, 1000)
}

// checkLineDataset validates an embedded polyline dataset (Coastlines,
// Borders) has a plausible number of polylines/points and every coordinate
// falls within valid lat/lon ranges — catching a bad regeneration (e.g. a
// lat/lon swap) without needing to eyeball the actual shapes.
func checkLineDataset(t *testing.T, name string, lines [][]Point, minLines, minPoints int) {
	t.Helper()
	if len(lines) < minLines {
		t.Fatalf("%s: expected at least %d polylines, got %d", name, minLines, len(lines))
	}
	total := 0
	for i, line := range lines {
		if len(line) < 2 {
			t.Fatalf("%s: polyline %d has fewer than 2 points: %v", name, i, line)
		}
		for _, p := range line {
			if p.Lat < -90 || p.Lat > 90 {
				t.Fatalf("%s: polyline %d: latitude out of range: %v", name, i, p)
			}
			if p.Lon < -180 || p.Lon > 180 {
				t.Fatalf("%s: polyline %d: longitude out of range: %v", name, i, p)
			}
			total++
		}
	}
	if total < minPoints {
		t.Fatalf("%s: expected at least %d total points, got %d", name, minPoints, total)
	}
}

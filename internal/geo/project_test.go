package geo

import "testing"

func TestAutoFitCentersOnNodes(t *testing.T) {
	p := AutoFit([]float64{10, 20}, []float64{-30, -20}, 80, 24)
	if p.CenterLat != 15 || p.CenterLon != -25 {
		t.Fatalf("unexpected center: %+v", p)
	}
	col, row, ok := p.Project(15, -25)
	if !ok {
		t.Fatal("expected center point to be within viewport")
	}
	if col != 40 || row != 12 {
		t.Fatalf("expected center point near middle of grid, got col=%d row=%d", col, row)
	}
}

func TestProjectOutOfBounds(t *testing.T) {
	p := AutoFit([]float64{0}, []float64{0}, 40, 20)
	_, _, ok := p.Project(89, 179)
	if ok {
		t.Fatal("expected far-away point to be out of bounds")
	}
}

// TestAutoFitCoversWideLongitudeSpread guards against a real bug: SpanLat
// alone used to be derived purely from the latitude spread, so a dataset
// much wider in longitude than tall in latitude (e.g. a mesh network
// spanning BC to Quebec — roughly 50 degrees of longitude but under 15 of
// latitude) got its longitude silently cropped even in the "auto-fit" view,
// hiding most real positions off-screen.
func TestAutoFitCoversWideLongitudeSpread(t *testing.T) {
	lats := []float64{49.2, 49.3, 45.4, 45.3} // Vancouver-area + Ottawa-area
	lons := []float64{-123.1, -123.0, -75.7, -75.6}
	p := AutoFit(lats, lons, 130, 37)

	for i := range lats {
		col, row, ok := p.Project(lats[i], lons[i])
		if !ok {
			t.Fatalf("point %d (%v,%v) fell outside the auto-fit viewport at col=%d row=%d", i, lats[i], lons[i], col, row)
		}
	}
}

func TestZoomAndPan(t *testing.T) {
	p := AutoFit([]float64{0, 10}, []float64{0, 10}, 40, 20)
	zoomed := p.Zoom(0.5)
	if zoomed.SpanLat >= p.SpanLat {
		t.Fatalf("expected zoom-in to shrink span: %v -> %v", p.SpanLat, zoomed.SpanLat)
	}
	panned := p.Pan(0.1, 0)
	if panned.CenterLat <= p.CenterLat {
		t.Fatalf("expected pan to shift center lat upward: %v -> %v", p.CenterLat, panned.CenterLat)
	}
}

// TestPanCellsMovesExactlyOneCellRegardlessOfZoom guards against the
// original Pan()'s issue: its percentage-of-span step moves further in
// absolute/cell terms the more zoomed out the view is, overshooting when
// fine-tuning a position. PanCells should move the same one grid cell at
// any zoom level.
func TestPanCellsMovesExactlyOneCellRegardlessOfZoom(t *testing.T) {
	for _, spanLat := range []float64{1, 10, 90} {
		p := Projector{CenterLat: 0, CenterLon: 0, SpanLat: spanLat, Width: 40, Height: 20}
		startCol, startRow, ok := p.Project(p.CenterLat, p.CenterLon)
		if !ok {
			t.Fatalf("span=%v: expected center to be on screen", spanLat)
		}
		moved := p.PanCells(1, 1)
		newCol, newRow, ok := moved.Project(p.CenterLat, p.CenterLon)
		if !ok {
			t.Fatalf("span=%v: expected original center to still be on screen after a 1-cell pan", spanLat)
		}
		// the original center point should now appear exactly one cell
		// away from where it was, in the opposite direction of the pan
		if gotDCol, wantDCol := startCol-newCol, 1; gotDCol != wantDCol {
			t.Fatalf("span=%v: expected column to shift by %d, got %d", spanLat, wantDCol, gotDCol)
		}
		if gotDRow, wantDRow := startRow-newRow, -1; gotDRow != wantDRow {
			t.Fatalf("span=%v: expected row to shift by %d, got %d", spanLat, wantDRow, gotDRow)
		}
	}
}

// Package geo projects lat/lon coordinates onto a terminal character grid
// for the ascii map view — no tile fetching, no image rendering.
package geo

import "math"

// cellAspect approximates how much taller a terminal character cell is than
// it is wide, so a degree-span looks proportionate rather than squashed.
const cellAspect = 2.0

// Projector maps lat/lon onto a Width x Height terminal grid centered on
// CenterLat/CenterLon, showing SpanLat degrees of latitude top-to-bottom.
type Projector struct {
	CenterLat, CenterLon float64
	SpanLat              float64
	Width, Height        int
}

// AutoFit frames every given position with padding. Falls back to a wide
// default span when there are no positioned nodes yet.
//
// SpanLat alone determines the projector's scale (see lonSpan, which derives
// the visible longitude range from it rather than tracking it separately),
// so fitting the data requires picking whichever SpanLat is large enough to
// cover BOTH the actual latitude spread AND the actual longitude spread —
// using latitude alone silently cropped any dataset wider (in longitude)
// than it was tall (in latitude), e.g. a network spread across a whole
// country's width, hiding most of it off-screen even in the "auto-fit" view.
func AutoFit(lats, lons []float64, width, height int) Projector {
	if len(lats) == 0 {
		return Projector{CenterLat: 20, CenterLon: 0, SpanLat: 140, Width: width, Height: height}
	}
	minLat, maxLat := lats[0], lats[0]
	minLon, maxLon := lons[0], lons[0]
	for i := range lats {
		minLat = math.Min(minLat, lats[i])
		maxLat = math.Max(maxLat, lats[i])
		minLon = math.Min(minLon, lons[i])
		maxLon = math.Max(maxLon, lons[i])
	}
	centerLat := (minLat + maxLat) / 2
	centerLon := (minLon + maxLon) / 2

	latSpanNeeded := (maxLat - minLat) * 1.4
	if latSpanNeeded < 1 {
		latSpanNeeded = 1
	}

	lonRangeNeeded := (maxLon - minLon) * 1.4
	if lonRangeNeeded < 1 {
		lonRangeNeeded = 1
	}
	// Invert lonSpan()'s formula to find the SpanLat that would make the
	// projector's derived longitude span cover lonRangeNeeded.
	cosLat := math.Cos(centerLat * math.Pi / 180)
	if cosLat < 0.15 {
		cosLat = 0.15
	}
	latSpanForLon := lonRangeNeeded * cosLat * (float64(height) * cellAspect) / float64(width)

	spanLat := math.Max(latSpanNeeded, latSpanForLon)
	if spanLat > 170 {
		spanLat = 170
	}

	return Projector{
		CenterLat: centerLat,
		CenterLon: centerLon,
		SpanLat:   spanLat,
		Width:     width,
		Height:    height,
	}
}

func (p Projector) lonSpan() float64 {
	cosLat := math.Cos(p.CenterLat * math.Pi / 180)
	if cosLat < 0.15 {
		cosLat = 0.15 // clamp near the poles so longitude span doesn't blow up
	}
	widthDeg := p.SpanLat * (float64(p.Width) / (float64(p.Height) * cellAspect))
	return widthDeg / cosLat
}

// Project returns the terminal cell for lat/lon and whether it's within the
// current viewport.
func (p Projector) Project(lat, lon float64) (col, row int, ok bool) {
	if p.Width <= 0 || p.Height <= 0 {
		return 0, 0, false
	}
	spanLon := p.lonSpan()
	dLat := lat - p.CenterLat
	dLon := lon - p.CenterLon
	for dLon > 180 {
		dLon -= 360
	}
	for dLon < -180 {
		dLon += 360
	}

	x := (dLon/spanLon + 0.5) * float64(p.Width)
	y := (0.5 - dLat/p.SpanLat) * float64(p.Height) // north up

	col = int(math.Round(x))
	row = int(math.Round(y))
	ok = col >= 0 && col < p.Width && row >= 0 && row < p.Height
	return col, row, ok
}

// Zoom scales the visible span; factor<1 zooms in, factor>1 zooms out.
func (p Projector) Zoom(factor float64) Projector {
	p.SpanLat *= factor
	switch {
	case p.SpanLat < 0.01:
		p.SpanLat = 0.01
	case p.SpanLat > 170:
		p.SpanLat = 170
	}
	return p
}

// Pan shifts the center by a fraction of the current viewport span.
func (p Projector) Pan(dLatFrac, dLonFrac float64) Projector {
	p.CenterLat += dLatFrac * p.SpanLat
	p.CenterLon += dLonFrac * p.lonSpan()
	return p.clampLat()
}

// PanCells shifts the center by an exact number of grid cells rather than a
// fraction of the viewport, so a nudge always moves the same visible amount
// (one cell) regardless of current zoom level — unlike Pan, whose
// percentage-of-span step moves further and further in absolute/cell terms
// the more zoomed out the view is, overshooting when fine-tuning a position.
func (p Projector) PanCells(dRows, dCols int) Projector {
	if p.Height > 0 {
		p.CenterLat += float64(dRows) * (p.SpanLat / float64(p.Height))
	}
	if p.Width > 0 {
		p.CenterLon += float64(dCols) * (p.lonSpan() / float64(p.Width))
	}
	return p.clampLat()
}

func (p Projector) clampLat() Projector {
	switch {
	case p.CenterLat > 90:
		p.CenterLat = 90
	case p.CenterLat < -90:
		p.CenterLat = -90
	}
	return p
}

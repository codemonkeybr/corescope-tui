package ui

import (
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"
	"github.com/tesso/corescope-tui/internal/client"
	"github.com/tesso/corescope-tui/internal/store"
)

const (
	animDuration  = 900 * time.Millisecond // how long a travelling ray takes to cross its whole path
	pulseDuration = 350 * time.Millisecond // how long a source-only pulse stays lit
	maxAnims      = 60                     // bounds memory regardless of live traffic volume
)

// mapAnim is one brief animated event: a single point (a plain pulse), or a
// multi-hop chain of waypoints a travelling ray moves across in order.
type mapAnim struct {
	start       time.Time
	waypoints   []client.LatLon
	payloadType client.PayloadType
}

// payloadTypeOrder fixes a stable position for each known payload type
// around a hue wheel (see payloadTypeColor) — order doesn't carry meaning
// beyond giving every type a distinct, reproducible color.
var payloadTypeOrder = []client.PayloadType{
	0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0A, 0x0B, 0x0F,
}

// payloadTypeColor gives each MeshCore payload type (ADVERT, TXT_MSG, REQ,
// ...) its own distinct, stable color, evenly spaced around the hue wheel,
// so a travelling packet's color tells you what *kind* of packet it is at a
// glance — and, as a side effect, makes simultaneous animations of
// different types visually distinguishable from each other. Unknown types
// fall back to a neutral muted tone rather than guessing.
func payloadTypeColor(pt client.PayloadType) lipgloss.Color {
	for i, t := range payloadTypeOrder {
		if t == pt {
			hue := float64(i) * 360.0 / float64(len(payloadTypeOrder))
			return lipgloss.Color(colorful.Hsl(hue, 0.7, 0.6).Hex())
		}
	}
	return colorMuted
}

func (m *mapModel) addAnim(a mapAnim) {
	m.anims = append(m.anims, a)
	cutoff := time.Now().Add(-animDuration)
	kept := m.anims[:0]
	for _, ev := range m.anims {
		if ev.start.After(cutoff) {
			kept = append(kept, ev)
		}
	}
	m.anims = kept
	if len(m.anims) > maxAnims {
		m.anims = m.anims[len(m.anims)-maxAnims:]
	}
}

// AnimatePacket records a brief map animation for a live packet: a
// travelling ray across the packet's real route, ending at the observer
// that reported it, or a plain pulse at the observer if no hop in the route
// is resolvable to a position.
//
// The route's waypoints come from one of two sources depending on payload
// type:
//   - ADVERT packets carry the advertiser's own pubkey, name, and exact
//     lat/lon directly in their payload (see Packet.AdvertInfo), so that's
//     used as the single starting point — more precise than a node-list
//     lookup, and available even for a brand-new node not yet in our
//     REST-fetched snapshot.
//   - Every other payload type only carries ambiguous hash-prefixed hop
//     references in PathJSON — but CoreScope's server already resolves
//     those to full pubkeys for us in ResolvedPath (null where even the
//     server couldn't disambiguate one), which we look up against our
//     already-fetched node list for positions. This is what makes it
//     possible to animate a real multi-hop route (e.g. your own message
//     traveling across several repeaters) without reimplementing
//     CoreScope's own hash-disambiguation logic.
func (m *mapModel) AnimatePacket(p client.Packet, st *store.State) {
	var waypoints []client.LatLon

	if _, _, lat, lon, ok := p.AdvertInfo(); ok {
		waypoints = append(waypoints, client.LatLon{Lat: lat, Lon: lon})
	} else {
		for _, pubkey := range p.ResolvedHops() {
			if n, ok := st.Node(pubkey); ok && n.HasPosition() {
				waypoints = append(waypoints, client.LatLon{Lat: n.Lat, Lon: n.Lon})
			}
		}
	}

	if obs, ok := st.Observer(p.ObserverID); ok && obs.HasPosition() {
		waypoints = append(waypoints, client.LatLon{Lat: obs.Lat, Lon: obs.Lon})
	}

	if len(waypoints) == 0 {
		return
	}
	m.addAnim(mapAnim{start: time.Now(), waypoints: waypoints, payloadType: p.PayloadType})
}

// drawAnims overlays active animations onto an already-plotted node grid,
// leaving node glyphs untouched (a ray never overwrites a cell that isn't
// blank) so it reads as motion passing between nodes rather than replacing
// them.
func (m mapModel) drawAnims(grid [][]rune, styleGrid [][]lipgloss.Style) {
	now := time.Now()
	dimStyle := lipgloss.NewStyle().Foreground(colorMuted)

	for _, a := range m.anims {
		elapsed := now.Sub(a.start)
		if elapsed > animDuration {
			continue
		}
		travelStyle := lipgloss.NewStyle().Bold(true).Foreground(payloadTypeColor(a.payloadType))

		if len(a.waypoints) == 1 {
			if col, row, ok := m.proj.Project(a.waypoints[0].Lat, a.waypoints[0].Lon); ok && elapsed < pulseDuration {
				grid[row][col] = '●'
				styleGrid[row][col] = travelStyle
			}
			continue
		}

		pts, anyOnScreen := m.buildPathPoints(a.waypoints)
		if !anyOnScreen || len(pts) == 0 {
			continue
		}
		for _, pt := range pts {
			if m.inBounds(pt[0], pt[1]) && grid[pt[1]][pt[0]] == ' ' {
				grid[pt[1]][pt[0]] = '·'
				styleGrid[pt[1]][pt[0]] = dimStyle
			}
		}
		progress := float64(elapsed) / float64(animDuration)
		idx := int(progress * float64(len(pts)-1))
		if idx >= 0 && idx < len(pts) && m.inBounds(pts[idx][0], pts[idx][1]) {
			grid[pts[idx][1]][pts[idx][0]] = '✦'
			styleGrid[pts[idx][1]][pts[idx][0]] = travelStyle
		}
	}
}

func (m mapModel) inBounds(x, y int) bool {
	return x >= 0 && x < m.width && y >= 0 && y < m.height
}

// buildPathPoints projects every waypoint and concatenates the Bresenham
// line between each consecutive pair into one ordered point list spanning
// the whole route, for the travelling dot to move across as a single unit.
func (m mapModel) buildPathPoints(waypoints []client.LatLon) ([][2]int, bool) {
	var allPts [][2]int
	anyOnScreen := false
	var prevCol, prevRow int
	havePrev := false
	// When an off-screen waypoint is zoomed in on tightly, its projected
	// column/row can be arbitrarily distant (small spans amplify
	// degrees-to-cells scale a lot) — stop extending the path at a segment
	// that implausibly long rather than risk iterating a huge point list
	// for a route that's mostly not visible anyway.
	maxSteps := 4 * (m.width + m.height)

	for _, wp := range waypoints {
		col, row, ok := m.proj.Project(wp.Lat, wp.Lon)
		if ok {
			anyOnScreen = true
		}
		if !havePrev {
			allPts = append(allPts, [2]int{col, row})
			prevCol, prevRow, havePrev = col, row, true
			continue
		}
		if absInt(col-prevCol) > maxSteps || absInt(row-prevRow) > maxSteps {
			break
		}
		seg := bresenhamLine(prevCol, prevRow, col, row)
		if len(seg) > 0 {
			seg = seg[1:] // first point is the previous waypoint, already appended
		}
		allPts = append(allPts, seg...)
		prevCol, prevRow = col, row
	}
	return allPts, anyOnScreen
}

// bresenhamLine returns every grid cell on the straight line between two
// points, in order from (x0,y0) to (x1,y1).
func bresenhamLine(x0, y0, x1, y1 int) [][2]int {
	var pts [][2]int
	dx := absInt(x1 - x0)
	dy := -absInt(y1 - y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	x, y := x0, y0
	for {
		pts = append(pts, [2]int{x, y})
		if x == x1 && y == y1 {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x += sx
		}
		if e2 <= dx {
			err += dx
			y += sy
		}
	}
	return pts
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

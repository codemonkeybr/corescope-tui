package ui

import (
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/tesso/corescope-tui/internal/client"
	"github.com/tesso/corescope-tui/internal/geo"
)

// BenchmarkDrawAnimsLongPath covers the per-point gradient color computation
// added for hop-order coloring, using a deliberately long multi-hop route
// (real ones seen in practice run up to ~17 hops, plenty of grid cells
// between them) to check it doesn't cost meaningfully more than the flat
// single-color style it replaced.
func BenchmarkDrawAnimsLongPath(b *testing.B) {
	m := mapModel{
		proj:   geo.AutoFit([]float64{20, 50}, []float64{-130, -60}, 130, 37),
		width:  130,
		height: 37,
	}
	waypoints := make([]client.LatLon, 20)
	for i := range waypoints {
		waypoints[i] = client.LatLon{
			Lat: 20 + float64(i),
			Lon: -130 + float64(i)*3,
		}
	}
	m.anims = []mapAnim{{start: time.Now(), waypoints: waypoints}}

	grid := make([][]rune, m.height)
	styleGrid := make([][]lipgloss.Style, m.height)
	for r := range grid {
		grid[r] = make([]rune, m.width)
		styleGrid[r] = make([]lipgloss.Style, m.width)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for r := range grid {
			for c := range grid[r] {
				grid[r][c] = ' '
			}
		}
		m.drawAnims(grid, styleGrid)
	}
}

package ui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/tesso/corescope-tui/internal/geo"
)

func BenchmarkDrawCoastlines(b *testing.B) {
	m := mapModel{
		proj:   geo.AutoFit([]float64{20, 50}, []float64{-130, -60}, 130, 37),
		width:  130,
		height: 37,
	}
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
		m.drawCoastlines(grid, styleGrid)
	}
}

// BenchmarkDrawGeoLayers covers the combined per-frame cost of both
// background layers together (coastlines + borders), which is what
// renderMap actually pays every animation tick on the map tab.
func BenchmarkDrawGeoLayers(b *testing.B) {
	m := mapModel{
		proj:   geo.AutoFit([]float64{20, 50}, []float64{-130, -60}, 130, 37),
		width:  130,
		height: 37,
	}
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
		m.drawCoastlines(grid, styleGrid)
		m.drawBorders(grid, styleGrid)
	}
}

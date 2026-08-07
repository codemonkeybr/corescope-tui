package ui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/tesso/corescope-tui/internal/geo"
)

// drawCoastlines renders the embedded world coastline outline (see
// internal/geo/coastlines_data.go) as a faint background layer, purely for
// geographic orientation — "what am I looking at" — since otherwise nodes
// are just dots floating in blank space. It must run before node/animation
// plotting in renderMap so those naturally draw on top of it.
func (m mapModel) drawCoastlines(grid [][]rune, styleGrid [][]lipgloss.Style) {
	style := lipgloss.NewStyle().Foreground(colorCoastline)
	maxSteps := 4 * (m.width + m.height)

	for _, line := range geo.Coastlines {
		if len(line) == 0 {
			continue
		}
		prevCol, prevRow, prevOK := m.proj.Project(line[0].Lat, line[0].Lon)
		for i := 1; i < len(line); i++ {
			col, row, ok := m.proj.Project(line[i].Lat, line[i].Lon)
			if (prevOK || ok) && absInt(col-prevCol) <= maxSteps && absInt(row-prevRow) <= maxSteps {
				for _, pt := range bresenhamLine(prevCol, prevRow, col, row) {
					if m.inBounds(pt[0], pt[1]) && grid[pt[1]][pt[0]] == ' ' {
						grid[pt[1]][pt[0]] = '.'
						styleGrid[pt[1]][pt[0]] = style
					}
				}
			}
			prevCol, prevRow, prevOK = col, row, ok
		}
	}
}
